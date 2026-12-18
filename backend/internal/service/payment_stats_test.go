//go:build unit

package service

import (
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

func TestComputeBasicStatsGroupsAmountsByCurrency(t *testing.T) {
	t.Parallel()

	todayStart := time.Date(2026, time.July, 25, 0, 0, 0, 0, time.UTC)
	yesterday := todayStart.Add(-time.Hour)
	today := todayStart.Add(time.Hour)
	orders := []*dbent.PaymentOrder{
		paymentStatsTestOrder(1, "alice@example.com", "CNY", 10, &today),
		paymentStatsTestOrder(2, "bob@example.com", "USD", 10, &today),
		paymentStatsTestOrder(1, "alice@example.com", "CNY", 5, &yesterday),
	}

	stats := &DashboardStats{}
	computeBasicStats(stats, orders, nil, todayStart)

	require.Equal(t, CurrencyAmounts{"CNY": 15, "USD": 10}, stats.TotalAmount)
	require.Equal(t, CurrencyAmounts{"CNY": 10, "USD": 10}, stats.TodayAmount)
	require.Equal(t, CurrencyAmounts{"CNY": 7.5, "USD": 10}, stats.AvgAmount)
	require.Equal(t, 3, stats.TotalCount)
	require.Equal(t, 2, stats.TodayCount)
}

func TestPaymentDashboardBreakdownsGroupAmountsAndRankingsByCurrency(t *testing.T) {
	t.Parallel()

	firstDay := time.Date(2026, time.July, 24, 12, 0, 0, 0, time.UTC)
	secondDay := firstDay.AddDate(0, 0, 1)
	orders := []*dbent.PaymentOrder{
		paymentStatsTestOrder(1, "alice@example.com", "CNY", 5.555, &firstDay),
		paymentStatsTestOrder(2, "bob@example.com", "CNY", 10, &firstDay),
		paymentStatsTestOrder(1, "alice@example.com", "USD", 20, &secondDay),
		paymentStatsTestOrder(2, "bob@example.com", "USD", 10, &secondDay),
	}
	orders[0].PaymentType = "stripe"
	orders[1].PaymentType = "stripe"
	orders[2].PaymentType = "stripe"
	orders[3].PaymentType = "alipay"

	daily := buildDailySeries(orders, nil, firstDay.AddDate(0, 0, -1), 2)
	require.Equal(t, []DailyStats{
		{Date: "2026-07-24", Amount: CurrencyAmounts{"CNY": 15.56}, Count: 2},
		{Date: "2026-07-25", Amount: CurrencyAmounts{"USD": 30}, Count: 2},
	}, daily)

	methods := buildMethodDistribution(orders, nil)
	require.Equal(t, []PaymentMethodStat{
		{Type: "alipay", Amount: CurrencyAmounts{"USD": 10}, Count: 1},
		{Type: "stripe", Amount: CurrencyAmounts{"CNY": 15.56, "USD": 20}, Count: 3},
	}, methods)

	users := buildTopUsers(orders, nil)
	require.Equal(t, TopUsersByCurrency{
		"CNY": {
			{UserID: 2, Email: "bob@example.com", Amount: 10},
			{UserID: 1, Email: "alice@example.com", Amount: 5.56},
		},
		"USD": {
			{UserID: 1, Email: "alice@example.com", Amount: 20},
			{UserID: 2, Email: "bob@example.com", Amount: 10},
		},
	}, users)
}

func TestPaymentDashboardIncludesRedeemCodeIncome(t *testing.T) {
	t.Parallel()

	todayStart := time.Date(2026, time.July, 25, 0, 0, 0, 0, time.UTC)
	usedAt := todayStart.Add(2 * time.Hour)
	redeems := []redeemIncomeRecord{
		{UserID: 1, Email: "alice@example.com", Amount: 10, UsedAt: usedAt},
		{UserID: 2, Email: "bob@example.com", Amount: 20, UsedAt: usedAt},
	}

	stats := &DashboardStats{}
	computeBasicStats(stats, nil, redeems, todayStart)
	require.Equal(t, CurrencyAmounts{"CNY": 30}, stats.TotalAmount)
	require.Equal(t, CurrencyAmounts{"CNY": 30}, stats.TodayAmount)
	require.Equal(t, CurrencyAmounts{"CNY": 15}, stats.AvgAmount)
	require.Equal(t, CurrencyAmounts{"CNY": 30}, stats.RedeemAmount)
	require.Equal(t, 2, stats.TotalCount)
	require.Equal(t, 2, stats.TodayCount)
	require.Equal(t, 2, stats.RedeemCount)

	methods := buildMethodDistribution(nil, redeems)
	require.Equal(t, []PaymentMethodStat{
		{Type: "redeem_code", Amount: CurrencyAmounts{"CNY": 30}, Count: 2},
	}, methods)

	users := buildTopUsers(nil, redeems)
	require.Equal(t, TopUsersByCurrency{
		"CNY": {
			{UserID: 2, Email: "bob@example.com", Amount: 20},
			{UserID: 1, Email: "alice@example.com", Amount: 10},
		},
	}, users)

	daily := buildDailySeries(nil, redeems, todayStart.AddDate(0, 0, -1), 2)
	require.Equal(t, []DailyStats{
		{Date: "2026-07-25", Amount: CurrencyAmounts{"CNY": 30}, Count: 2},
		{Date: "2026-07-26", Amount: CurrencyAmounts{}},
	}, daily)
}

func TestPaymentDashboardMergesRedeemIncomeWithCNYOrders(t *testing.T) {
	t.Parallel()

	todayStart := time.Date(2026, time.July, 25, 0, 0, 0, 0, time.UTC)
	paidAt := todayStart.Add(2 * time.Hour)
	order := paymentStatsTestOrder(1, "alice@example.com", "CNY", 10, &paidAt)
	order.PaymentType = "alipay"
	orders := []*dbent.PaymentOrder{order}
	redeems := []redeemIncomeRecord{
		{UserID: 2, Email: "bob@example.com", Amount: 20, UsedAt: paidAt},
	}

	stats := &DashboardStats{}
	computeBasicStats(stats, orders, redeems, todayStart)
	require.Equal(t, CurrencyAmounts{"CNY": 30}, stats.TotalAmount)
	require.Equal(t, CurrencyAmounts{"CNY": 30}, stats.TodayAmount)
	require.Equal(t, CurrencyAmounts{"CNY": 15}, stats.AvgAmount)
	require.Equal(t, CurrencyAmounts{"CNY": 20}, stats.RedeemAmount)
	require.Equal(t, 2, stats.TotalCount)
	require.Equal(t, 2, stats.TodayCount)
	require.Equal(t, 1, stats.RedeemCount)

	methods := buildMethodDistribution(orders, redeems)
	require.Equal(t, []PaymentMethodStat{
		{Type: "alipay", Amount: CurrencyAmounts{"CNY": 10}, Count: 1},
		{Type: "redeem_code", Amount: CurrencyAmounts{"CNY": 20}, Count: 1},
	}, methods)

	users := buildTopUsers(orders, redeems)
	require.Equal(t, TopUsersByCurrency{
		"CNY": {
			{UserID: 2, Email: "bob@example.com", Amount: 20},
			{UserID: 1, Email: "alice@example.com", Amount: 10},
		},
	}, users)
}

func TestFilterRedeemIncomeCodesExcludesPaymentFulfillmentCodes(t *testing.T) {
	t.Parallel()

	codes := []*dbent.RedeemCode{
		{Code: "external-1"},
		{Code: "order-1"},
		{Code: "external-2"},
		{Code: "order-2"},
	}
	filtered := filterRedeemIncomeCodes(codes, map[string]struct{}{
		"order-1": {},
		"order-2": {},
	})
	require.Len(t, filtered, 2)
	require.Equal(t, "external-1", filtered[0].Code)
	require.Equal(t, "external-2", filtered[1].Code)

	require.Equal(t, codes, filterRedeemIncomeCodes(codes, nil))
}

func paymentStatsTestOrder(userID int64, email, currency string, amount float64, paidAt *time.Time) *dbent.PaymentOrder {
	return &dbent.PaymentOrder{
		UserID:           userID,
		UserEmail:        email,
		PayAmount:        amount,
		PaidAt:           paidAt,
		ProviderSnapshot: map[string]any{"currency": currency},
	}
}
