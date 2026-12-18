package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strconv"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/redeemcode"
	dbuser "github.com/Wei-Shaw/sub2api/ent/user"
)

// --- Dashboard & Analytics ---

const (
	// Redeem code face values are RMB (CNY), matching the direct Alipay
	// revenue currency, so both sources aggregate into the same CNY bucket.
	redeemCodeIncomeCurrency = "CNY"
	redeemCodePaymentType    = "redeem_code"
)

// redeemIncomeRecord is a positive balance credit produced by redeeming a
// balance redeem code. These credits are funded through external card-key
// purchases, so they do not have a corresponding payment_orders row.
type redeemIncomeRecord struct {
	UserID int64
	Email  string
	Amount float64
	UsedAt time.Time
}

func (s *PaymentService) GetDashboardStats(ctx context.Context, days int) (*DashboardStats, error) {
	if days <= 0 {
		days = 30
	}
	now := time.Now()
	since := now.AddDate(0, 0, -days)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	paidStatuses := []string{OrderStatusCompleted, OrderStatusPaid, OrderStatusRecharging}

	orders, err := s.entClient.PaymentOrder.Query().
		Where(
			paymentorder.StatusIn(paidStatuses...),
			paymentorder.PaidAtGTE(since),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	redeemRecords, err := s.loadRedeemIncomeRecords(ctx, since)
	if err != nil {
		return nil, err
	}

	st := &DashboardStats{}
	computeBasicStats(st, orders, redeemRecords, todayStart)

	st.PendingOrders, err = s.entClient.PaymentOrder.Query().
		Where(paymentorder.StatusEQ(OrderStatusPending)).
		Count(ctx)
	if err != nil {
		return nil, err
	}

	st.DailySeries = buildDailySeries(orders, redeemRecords, since, days)
	st.PaymentMethods = buildMethodDistribution(orders, redeemRecords)
	st.TopUsers = buildTopUsers(orders, redeemRecords)

	return st, nil
}

func (s *PaymentService) loadRedeemIncomeRecords(ctx context.Context, since time.Time) ([]redeemIncomeRecord, error) {
	if s == nil || s.entClient == nil {
		return nil, nil
	}
	codes, err := s.entClient.RedeemCode.Query().
		Where(
			redeemcode.TypeEQ(RedeemTypeBalance),
			redeemcode.StatusEQ(StatusUsed),
			redeemcode.ValueGT(0),
			redeemcode.UsedAtGTE(since),
		).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query redeem code income: %w", err)
	}
	if len(codes) == 0 {
		return nil, nil
	}

	// Direct-payment balance orders are fulfilled by creating and redeeming a
	// code equal to payment_orders.recharge_code. Those are already counted via
	// PaymentOrder, so exclude them here to avoid double-counting revenue. Only
	// independent card-key redemptions (and other manual balance codes) remain.
	codeValues := make([]string, 0, len(codes))
	for _, code := range codes {
		codeValues = append(codeValues, code.Code)
	}
	linkedOrders, err := s.entClient.PaymentOrder.Query().
		Where(paymentorder.RechargeCodeIn(codeValues...)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query payment fulfillment redeem codes: %w", err)
	}
	linkedCodes := make(map[string]struct{}, len(linkedOrders))
	for _, order := range linkedOrders {
		if order.RechargeCode != "" {
			linkedCodes[order.RechargeCode] = struct{}{}
		}
	}
	codes = filterRedeemIncomeCodes(codes, linkedCodes)
	if len(codes) == 0 {
		return nil, nil
	}

	userIDs := make([]int64, 0, len(codes))
	seen := make(map[int64]struct{}, len(codes))
	for _, code := range codes {
		if code.UsedBy == nil {
			continue
		}
		if _, ok := seen[*code.UsedBy]; !ok {
			seen[*code.UsedBy] = struct{}{}
			userIDs = append(userIDs, *code.UsedBy)
		}
	}
	emails := make(map[int64]string, len(userIDs))
	if len(userIDs) > 0 {
		users, err := s.entClient.User.Query().Where(dbuser.IDIn(userIDs...)).All(ctx)
		if err != nil {
			return nil, fmt.Errorf("query redeem code users: %w", err)
		}
		for _, u := range users {
			emails[u.ID] = u.Email
		}
	}

	records := make([]redeemIncomeRecord, 0, len(codes))
	for _, code := range codes {
		if code.UsedAt == nil {
			continue
		}
		var userID int64
		if code.UsedBy != nil {
			userID = *code.UsedBy
		}
		email := emails[userID]
		if email == "" && userID > 0 {
			email = fmt.Sprintf("#%d", userID)
		}
		records = append(records, redeemIncomeRecord{
			UserID: userID,
			Email:  email,
			Amount: code.Value,
			UsedAt: *code.UsedAt,
		})
	}
	return records, nil
}

// filterRedeemIncomeCodes drops redeem codes that belong to direct payment
// orders so ordinary gateway revenue is not counted a second time.
func filterRedeemIncomeCodes(codes []*dbent.RedeemCode, linkedCodes map[string]struct{}) []*dbent.RedeemCode {
	if len(linkedCodes) == 0 {
		return codes
	}
	filtered := make([]*dbent.RedeemCode, 0, len(codes))
	for _, code := range codes {
		if code == nil {
			continue
		}
		if _, linked := linkedCodes[code.Code]; linked {
			continue
		}
		filtered = append(filtered, code)
	}
	return filtered
}

func computeBasicStats(st *DashboardStats, orders []*dbent.PaymentOrder, redeems []redeemIncomeRecord, todayStart time.Time) {
	st.TotalAmount = make(CurrencyAmounts)
	st.TodayAmount = make(CurrencyAmounts)
	st.AvgAmount = make(CurrencyAmounts)
	st.RedeemAmount = make(CurrencyAmounts)
	currencyCounts := make(map[string]int)
	var todayCount int
	for _, o := range orders {
		currency := PaymentOrderCurrency(o)
		st.TotalAmount[currency] += o.PayAmount
		currencyCounts[currency]++
		st.TotalCount++
		if o.PaidAt != nil && !o.PaidAt.Before(todayStart) {
			st.TodayAmount[currency] += o.PayAmount
			todayCount++
		}
	}
	for _, r := range redeems {
		st.TotalAmount[redeemCodeIncomeCurrency] += r.Amount
		st.RedeemAmount[redeemCodeIncomeCurrency] += r.Amount
		st.RedeemCount++
		currencyCounts[redeemCodeIncomeCurrency]++
		st.TotalCount++
		if !r.UsedAt.IsZero() && !r.UsedAt.Before(todayStart) {
			st.TodayAmount[redeemCodeIncomeCurrency] += r.Amount
			todayCount++
		}
	}
	st.TodayCount = todayCount
	for currency, totalAmount := range st.TotalAmount {
		st.AvgAmount[currency] = roundAmount(totalAmount / float64(currencyCounts[currency]))
	}
	roundCurrencyAmounts(st.TotalAmount)
	roundCurrencyAmounts(st.TodayAmount)
	roundCurrencyAmounts(st.RedeemAmount)
}

func buildDailySeries(orders []*dbent.PaymentOrder, redeems []redeemIncomeRecord, since time.Time, days int) []DailyStats {
	dailyMap := make(map[string]*DailyStats)
	add := func(at time.Time, currency string, amount float64) {
		if at.IsZero() {
			return
		}
		date := at.Format("2006-01-02")
		ds, ok := dailyMap[date]
		if !ok {
			ds = &DailyStats{Date: date, Amount: make(CurrencyAmounts)}
			dailyMap[date] = ds
		}
		ds.Amount[currency] += amount
		ds.Count++
	}
	for _, o := range orders {
		if o.PaidAt == nil {
			continue
		}
		add(*o.PaidAt, PaymentOrderCurrency(o), o.PayAmount)
	}
	for _, r := range redeems {
		add(r.UsedAt, redeemCodeIncomeCurrency, r.Amount)
	}
	series := make([]DailyStats, 0, days)
	for i := 0; i < days; i++ {
		date := since.AddDate(0, 0, i+1).Format("2006-01-02")
		if ds, ok := dailyMap[date]; ok {
			roundCurrencyAmounts(ds.Amount)
			series = append(series, *ds)
		} else {
			series = append(series, DailyStats{Date: date, Amount: make(CurrencyAmounts)})
		}
	}
	return series
}

func buildMethodDistribution(orders []*dbent.PaymentOrder, redeems []redeemIncomeRecord) []PaymentMethodStat {
	methodMap := make(map[string]*PaymentMethodStat)
	for _, o := range orders {
		ms, ok := methodMap[o.PaymentType]
		if !ok {
			ms = &PaymentMethodStat{Type: o.PaymentType, Amount: make(CurrencyAmounts)}
			methodMap[o.PaymentType] = ms
		}
		ms.Amount[PaymentOrderCurrency(o)] += o.PayAmount
		ms.Count++
	}
	if len(redeems) > 0 {
		ms, ok := methodMap[redeemCodePaymentType]
		if !ok {
			ms = &PaymentMethodStat{Type: redeemCodePaymentType, Amount: make(CurrencyAmounts)}
			methodMap[redeemCodePaymentType] = ms
		}
		for _, r := range redeems {
			ms.Amount[redeemCodeIncomeCurrency] += r.Amount
			ms.Count++
		}
	}
	methods := make([]PaymentMethodStat, 0, len(methodMap))
	for _, ms := range methodMap {
		roundCurrencyAmounts(ms.Amount)
		methods = append(methods, *ms)
	}
	sort.Slice(methods, func(i, j int) bool {
		return methods[i].Type < methods[j].Type
	})
	return methods
}

func buildTopUsers(orders []*dbent.PaymentOrder, redeems []redeemIncomeRecord) TopUsersByCurrency {
	userMap := make(map[string]map[int64]*TopUserStat)
	add := func(currency string, userID int64, email string, amount float64) {
		users, ok := userMap[currency]
		if !ok {
			users = make(map[int64]*TopUserStat)
			userMap[currency] = users
		}
		us, ok := users[userID]
		if !ok {
			us = &TopUserStat{UserID: userID, Email: email}
			users[userID] = us
		} else if us.Email == "" && email != "" {
			us.Email = email
		}
		us.Amount += amount
	}
	for _, o := range orders {
		add(PaymentOrderCurrency(o), o.UserID, o.UserEmail, o.PayAmount)
	}
	for _, r := range redeems {
		add(redeemCodeIncomeCurrency, r.UserID, r.Email, r.Amount)
	}
	result := make(TopUsersByCurrency, len(userMap))
	for currency, users := range userMap {
		userList := make([]*TopUserStat, 0, len(users))
		for _, us := range users {
			us.Amount = roundAmount(us.Amount)
			userList = append(userList, us)
		}
		sort.Slice(userList, func(i, j int) bool {
			return userList[i].Amount > userList[j].Amount
		})
		limit := topUsersLimit
		if len(userList) < limit {
			limit = len(userList)
		}
		result[currency] = make([]TopUserStat, 0, limit)
		for i := 0; i < limit; i++ {
			result[currency] = append(result[currency], *userList[i])
		}
	}
	return result
}

func roundCurrencyAmounts(amounts CurrencyAmounts) {
	for currency, amount := range amounts {
		amounts[currency] = roundAmount(amount)
	}
}

func roundAmount(amount float64) float64 {
	return math.Round(amount*100) / 100
}

// --- Audit Logs ---

func (s *PaymentService) writeAuditLog(ctx context.Context, oid int64, action, op string, detail map[string]any) {
	dj, _ := json.Marshal(detail)
	_, err := s.entClient.PaymentAuditLog.Create().SetOrderID(strconv.FormatInt(oid, 10)).SetAction(action).SetDetail(string(dj)).SetOperator(op).Save(ctx)
	if err != nil {
		slog.Error("audit log failed", "orderID", oid, "action", action, "error", err)
	}
}

func (s *PaymentService) GetOrderAuditLogs(ctx context.Context, oid int64) ([]*dbent.PaymentAuditLog, error) {
	return s.entClient.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(oid, 10))).Order(paymentauditlog.ByCreatedAt()).All(ctx)
}
