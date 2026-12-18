package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	// SettingExternalRechargeChannels stores administrator-configured external
	// card-key purchase channels. It is intentionally a plain setting instead of
	// payment provider configuration: the purchase happens on the external
	// platform and the user redeems the delivered code through /api/v1/redeem.
	SettingExternalRechargeChannels = "EXTERNAL_RECHARGE_CHANNELS"

	externalRechargeMaxChannels      = 20
	externalRechargeMaxProducts      = 100
	externalRechargeMaxNameRunes     = 100
	externalRechargeMaxTextRunes     = 2000
	externalRechargeMaxURLLength     = 2048
	externalRechargeMaxPriceLabelLen = 64
	externalRechargeMaxCreditAmount  = 1e9
)

// ExternalRechargeProduct describes one purchasable card-key product on an
// external card-selling platform. CreditAmount is the redeem-code face value
// in RMB (CNY). It may differ from the display price on the external platform.
type ExternalRechargeProduct struct {
	Name         string  `json:"name"`
	PriceLabel   string  `json:"price_label"`
	CreditAmount float64 `json:"credit_amount"`
	PurchaseURL  string  `json:"purchase_url"`
	Enabled      bool    `json:"enabled"`
	SortOrder    int     `json:"sort_order"`
}

// ExternalRechargeChannel describes an external storefront that sells prepaid
// redeem codes. The codes themselves are issued and redeemed by the existing
// redeem-code system; no payment order is created on this site.
type ExternalRechargeChannel struct {
	Name          string                    `json:"name"`
	Enabled       bool                      `json:"enabled"`
	IconURL       string                    `json:"icon_url,omitempty"`
	Instructions  string                    `json:"instructions,omitempty"`
	OrderQueryURL string                    `json:"order_query_url,omitempty"`
	SortOrder     int                       `json:"sort_order"`
	Products      []ExternalRechargeProduct `json:"products"`
}

func (s *PaymentConfigService) GetExternalRechargeChannels(ctx context.Context) ([]ExternalRechargeChannel, error) {
	if s == nil || s.settingRepo == nil {
		return []ExternalRechargeChannel{}, nil
	}
	values, err := s.settingRepo.GetMultiple(ctx, []string{SettingExternalRechargeChannels})
	if err != nil {
		return nil, fmt.Errorf("get external recharge channels: %w", err)
	}
	raw := strings.TrimSpace(values[SettingExternalRechargeChannels])
	if raw == "" {
		return []ExternalRechargeChannel{}, nil
	}
	var channels []ExternalRechargeChannel
	if err := json.Unmarshal([]byte(raw), &channels); err != nil {
		return nil, fmt.Errorf("parse external recharge channels: %w", err)
	}
	if channels == nil {
		channels = []ExternalRechargeChannel{}
	}
	for i := range channels {
		if channels[i].Products == nil {
			channels[i].Products = []ExternalRechargeProduct{}
		}
	}
	sortExternalRechargeChannels(channels)
	return channels, nil
}

// GetEnabledExternalRechargeChannels returns only channels and products that
// administrators have enabled. Channels with no enabled products are omitted
// so the storefront never renders an empty tab.
func (s *PaymentConfigService) GetEnabledExternalRechargeChannels(ctx context.Context) ([]ExternalRechargeChannel, error) {
	channels, err := s.GetExternalRechargeChannels(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]ExternalRechargeChannel, 0, len(channels))
	for _, channel := range channels {
		if !channel.Enabled {
			continue
		}
		products := make([]ExternalRechargeProduct, 0, len(channel.Products))
		for _, product := range channel.Products {
			if product.Enabled {
				products = append(products, product)
			}
		}
		if len(products) == 0 {
			continue
		}
		channel.Products = products
		result = append(result, channel)
	}
	return result, nil
}

// UpdateExternalRechargeChannels validates and persists the whole channel list.
// A nil list is normalized to an empty list so administrators can clear the
// configuration via PUT {"channels": []}.
func (s *PaymentConfigService) UpdateExternalRechargeChannels(ctx context.Context, channels []ExternalRechargeChannel) ([]ExternalRechargeChannel, error) {
	normalized, err := validateExternalRechargeChannels(channels)
	if err != nil {
		return nil, err
	}
	if s == nil || s.settingRepo == nil {
		return nil, fmt.Errorf("payment config service unavailable")
	}
	data, err := json.Marshal(normalized)
	if err != nil {
		return nil, fmt.Errorf("encode external recharge channels: %w", err)
	}
	if len(data) > 256*1024 {
		return nil, infraerrors.BadRequest("INVALID_EXTERNAL_RECHARGE_CHANNELS", "external recharge channel config is too large")
	}
	if err := s.settingRepo.Set(ctx, SettingExternalRechargeChannels, string(data)); err != nil {
		return nil, fmt.Errorf("save external recharge channels: %w", err)
	}
	return normalized, nil
}

func validateExternalRechargeChannels(in []ExternalRechargeChannel) ([]ExternalRechargeChannel, error) {
	if len(in) > externalRechargeMaxChannels {
		return nil, infraerrors.BadRequest("INVALID_EXTERNAL_RECHARGE_CHANNELS", fmt.Sprintf("at most %d external recharge channels are allowed", externalRechargeMaxChannels))
	}
	out := make([]ExternalRechargeChannel, 0, len(in))
	for ci := range in {
		channel := in[ci]
		channel.Name = strings.TrimSpace(channel.Name)
		channel.IconURL = strings.TrimSpace(channel.IconURL)
		channel.Instructions = strings.TrimSpace(channel.Instructions)
		channel.OrderQueryURL = strings.TrimSpace(channel.OrderQueryURL)

		if channel.Name == "" {
			return nil, invalidExternalRechargeChannel(fmt.Sprintf("channel #%d name is required", ci+1))
		}
		if utf8.RuneCountInString(channel.Name) > externalRechargeMaxNameRunes {
			return nil, invalidExternalRechargeChannel(fmt.Sprintf("channel #%d name is too long", ci+1))
		}
		if utf8.RuneCountInString(channel.Instructions) > externalRechargeMaxTextRunes {
			return nil, invalidExternalRechargeChannel(fmt.Sprintf("channel #%d instructions are too long", ci+1))
		}
		if err := validateExternalRechargeURL(channel.IconURL, "icon_url"); err != nil {
			return nil, err
		}
		if err := validateExternalRechargeURL(channel.OrderQueryURL, "order_query_url"); err != nil {
			return nil, err
		}
		if len(channel.Products) > externalRechargeMaxProducts {
			return nil, invalidExternalRechargeChannel(fmt.Sprintf("channel #%d has too many products", ci+1))
		}

		products := make([]ExternalRechargeProduct, 0, len(channel.Products))
		for pi := range channel.Products {
			product := channel.Products[pi]
			product.Name = strings.TrimSpace(product.Name)
			product.PriceLabel = strings.TrimSpace(product.PriceLabel)
			product.PurchaseURL = strings.TrimSpace(product.PurchaseURL)

			if product.Name == "" {
				return nil, invalidExternalRechargeChannel(fmt.Sprintf("channel #%d product #%d name is required", ci+1, pi+1))
			}
			if utf8.RuneCountInString(product.Name) > externalRechargeMaxNameRunes {
				return nil, invalidExternalRechargeChannel(fmt.Sprintf("channel #%d product #%d name is too long", ci+1, pi+1))
			}
			if utf8.RuneCountInString(product.PriceLabel) > externalRechargeMaxPriceLabelLen {
				return nil, invalidExternalRechargeChannel(fmt.Sprintf("channel #%d product #%d price label is too long", ci+1, pi+1))
			}
			if math.IsNaN(product.CreditAmount) || math.IsInf(product.CreditAmount, 0) ||
				product.CreditAmount <= 0 || product.CreditAmount > externalRechargeMaxCreditAmount {
				return nil, invalidExternalRechargeChannel(fmt.Sprintf("channel #%d product #%d credit_amount must be greater than 0", ci+1, pi+1))
			}
			if product.PurchaseURL == "" && product.Enabled {
				return nil, invalidExternalRechargeChannel(fmt.Sprintf("channel #%d product #%d purchase_url is required when enabled", ci+1, pi+1))
			}
			if err := validateExternalRechargeURL(product.PurchaseURL, "purchase_url"); err != nil {
				return nil, err
			}
			products = append(products, product)
		}
		channel.Products = products
		out = append(out, channel)
	}
	sortExternalRechargeChannels(out)
	return out, nil
}

func invalidExternalRechargeChannel(message string) error {
	return infraerrors.BadRequest("INVALID_EXTERNAL_RECHARGE_CHANNELS", message)
}

func validateExternalRechargeURL(raw, field string) error {
	if raw == "" {
		return nil
	}
	if len(raw) > externalRechargeMaxURLLength {
		return invalidExternalRechargeChannel(field + " is too long")
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return invalidExternalRechargeChannel(field + " must be a valid http(s) URL")
	}
	return nil
}

func sortExternalRechargeChannels(channels []ExternalRechargeChannel) {
	sort.SliceStable(channels, func(i, j int) bool {
		return channels[i].SortOrder < channels[j].SortOrder
	})
	for i := range channels {
		sort.SliceStable(channels[i].Products, func(a, b int) bool {
			return channels[i].Products[a].SortOrder < channels[i].Products[b].SortOrder
		})
	}
}
