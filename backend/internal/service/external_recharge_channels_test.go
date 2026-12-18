package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type externalRechargeSettingRepoStub struct {
	values map[string]string
}

func (s *externalRechargeSettingRepoStub) Get(context.Context, string) (*Setting, error) {
	return nil, errors.New("not implemented")
}

func (s *externalRechargeSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	return s.values[key], nil
}

func (s *externalRechargeSettingRepoStub) Set(_ context.Context, key, value string) error {
	s.values[key] = value
	return nil
}

func (s *externalRechargeSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := s.values[key]; ok {
			out[key] = value
		}
	}
	return out, nil
}

func (s *externalRechargeSettingRepoStub) SetMultiple(_ context.Context, values map[string]string) error {
	for key, value := range values {
		s.values[key] = value
	}
	return nil
}

func (s *externalRechargeSettingRepoStub) GetAll(context.Context) (map[string]string, error) {
	out := make(map[string]string, len(s.values))
	for key, value := range s.values {
		out[key] = value
	}
	return out, nil
}

func (s *externalRechargeSettingRepoStub) Delete(_ context.Context, key string) error {
	delete(s.values, key)
	return nil
}

func TestExternalRechargeChannelsUpdateFilterAndSort(t *testing.T) {
	t.Parallel()

	repo := &externalRechargeSettingRepoStub{values: make(map[string]string)}
	svc := &PaymentConfigService{settingRepo: repo}
	ctx := context.Background()

	channels := []ExternalRechargeChannel{
		{
			Name:          "链动小铺",
			Enabled:       true,
			OrderQueryURL: "https://www.ldxp.cn/order",
			SortOrder:     20,
			Products: []ExternalRechargeProduct{
				{Name: "余额卡 ¥50", PriceLabel: "¥50", CreditAmount: 50, PurchaseURL: "https://wzyp.cn/item/abc", Enabled: true, SortOrder: 2},
				{Name: "停售", PriceLabel: "¥10", CreditAmount: 10, PurchaseURL: "https://wzyp.cn/item/disabled", Enabled: false, SortOrder: 1},
			},
		},
		{
			Name:         "其他渠道",
			Enabled:      false,
			Instructions: "disabled channel",
			SortOrder:    10,
			Products:     []ExternalRechargeProduct{{Name: "余额卡 ¥100", CreditAmount: 100, PurchaseURL: "https://example.com/buy", Enabled: true}},
		},
	}

	updated, err := svc.UpdateExternalRechargeChannels(ctx, channels)
	require.NoError(t, err)
	require.Len(t, updated, 2)
	require.Equal(t, "其他渠道", updated[0].Name)
	require.Equal(t, "链动小铺", updated[1].Name)

	stored := repo.values[SettingExternalRechargeChannels]
	require.NotEmpty(t, stored)

	enabled, err := svc.GetEnabledExternalRechargeChannels(ctx)
	require.NoError(t, err)
	require.Len(t, enabled, 1)
	require.Equal(t, "链动小铺", enabled[0].Name)
	require.Len(t, enabled[0].Products, 1)
	require.Equal(t, "余额卡 ¥50", enabled[0].Products[0].Name)
	require.Equal(t, 50.0, enabled[0].Products[0].CreditAmount)

	all, err := svc.GetExternalRechargeChannels(ctx)
	require.NoError(t, err)
	require.Len(t, all, 2)
	require.Len(t, all[1].Products, 2)
}

func TestExternalRechargeChannelsValidation(t *testing.T) {
	t.Parallel()

	svc := &PaymentConfigService{settingRepo: &externalRechargeSettingRepoStub{values: make(map[string]string)}}
	validProduct := ExternalRechargeProduct{
		Name: "余额卡", PriceLabel: "¥10", CreditAmount: 10, PurchaseURL: "https://wzyp.cn/item/abc", Enabled: true,
	}
	tests := []struct {
		name     string
		channels []ExternalRechargeChannel
	}{
		{
			name:     "missing channel name",
			channels: []ExternalRechargeChannel{{Enabled: true, Products: []ExternalRechargeProduct{validProduct}}},
		},
		{
			name:     "missing product name",
			channels: []ExternalRechargeChannel{{Name: "chain", Enabled: true, Products: []ExternalRechargeProduct{{CreditAmount: 10, PurchaseURL: "https://example.com/buy", Enabled: true}}}},
		},
		{
			name:     "invalid purchase url scheme",
			channels: []ExternalRechargeChannel{{Name: "chain", Enabled: true, Products: []ExternalRechargeProduct{{Name: "p", CreditAmount: 10, PurchaseURL: "javascript:alert(1)", Enabled: true}}}},
		},
		{
			name:     "enabled product without purchase url",
			channels: []ExternalRechargeChannel{{Name: "chain", Enabled: true, Products: []ExternalRechargeProduct{{Name: "p", CreditAmount: 10, Enabled: true}}}},
		},
		{
			name:     "non-positive credit amount",
			channels: []ExternalRechargeChannel{{Name: "chain", Enabled: true, Products: []ExternalRechargeProduct{{Name: "p", CreditAmount: 0, PurchaseURL: "https://example.com/buy", Enabled: true}}}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.UpdateExternalRechargeChannels(context.Background(), tt.channels)
			require.Error(t, err)
		})
	}
}
