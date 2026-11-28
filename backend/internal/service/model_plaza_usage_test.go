//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

func TestModelPlazaManualPricingRecordsUsage(t *testing.T) {
	for _, platform := range []string{PlatformOpenAI, PlatformGrok, PlatformAnthropic, PlatformGemini, PlatformAntigravity} {
		t.Run(platform, func(t *testing.T) {
			ctx := context.Background()
			settings := NewSettingService(&panelRateLimitSettingRepo{}, &config.Config{})
			input, output, read, write5m, write1h := 2e-6, 8e-6, 0.25e-6, 3e-6, 5e-6
			require.NoError(t, settings.SetModelPlazaReferencePricing(ctx, platform, "manual-client", &ModelPlazaReferencePricing{
				InputPrice: &input, OutputPrice: &output, CacheReadPrice: &read,
				CacheWritePrice: &write5m, CacheWrite1hPrice: &write1h,
			}))
			repo := &openAIRecordUsageLogRepoStub{inserted: true}
			userRepo := &openAIRecordUsageUserRepoStub{}
			account := &Account{ID: 3, Platform: platform}
			if platform == PlatformOpenAI || platform == PlatformGrok {
				svc := newOpenAIRecordUsageServiceForTest(repo, userRepo, &openAIRecordUsageSubRepoStub{}, nil)
				svc.settingService = settings
				require.NoError(t, svc.RecordUsage(ctx, &OpenAIRecordUsageInput{
					Result: &OpenAIForwardResult{
						RequestID: "manual-openai", Model: "manual-client", UpstreamModel: "unknown-upstream",
						Usage: OpenAIUsage{InputTokens: 1600, OutputTokens: 200, CacheReadInputTokens: 100,
							CacheCreationInputTokens: 500, CacheCreation5mTokens: 200, CacheCreation1hTokens: 300},
						Duration: time.Second,
					},
					APIKey: &APIKey{ID: 2}, User: &User{ID: 1}, Account: account,
					ChannelUsageFields: ChannelUsageFields{OriginalModel: "manual-client"},
				}))
			} else {
				svc := newGatewayRecordUsageServiceForTest(repo, userRepo, &openAIRecordUsageSubRepoStub{})
				svc.settingService = settings
				require.NoError(t, svc.RecordUsage(ctx, &RecordUsageInput{
					Result: &ForwardResult{
						RequestID: "manual-gateway", Model: "manual-client", UpstreamModel: "unknown-upstream",
						Usage: ClaudeUsage{InputTokens: 1000, OutputTokens: 200, CacheReadInputTokens: 100,
							CacheCreationInputTokens: 500, CacheCreation5mTokens: 200, CacheCreation1hTokens: 300},
						Duration: time.Second,
					},
					APIKey: &APIKey{ID: 2}, User: &User{ID: 1}, Account: account,
					ChannelUsageFields: ChannelUsageFields{OriginalModel: "manual-client"},
				}))
			}
			require.NotNil(t, repo.lastLog)
			require.InDelta(t, 0.002, repo.lastLog.InputCost, 1e-12)
			require.InDelta(t, 0.0016, repo.lastLog.OutputCost, 1e-12)
			require.InDelta(t, 0.000025, repo.lastLog.CacheReadCost, 1e-12)
			require.InDelta(t, 0.0021, repo.lastLog.CacheCreationCost, 1e-12)
			require.InDelta(t, 0.005725, repo.lastLog.TotalCost, 1e-12)
			require.InDelta(t, 0.0062975, repo.lastLog.ActualCost, 1e-12)
			require.InDelta(t, repo.lastLog.ActualCost, userRepo.lastAmount, 1e-12)
		})
	}
}

func TestModelPlazaManualPricingPrecedenceAndCache(t *testing.T) {
	ctx := context.Background()
	repo := &panelRateLimitSettingRepo{}
	settings := NewSettingService(repo, &config.Config{})
	billing := NewBillingService(&config.Config{}, nil)
	input, output, zero := 2e-6, 8e-6, 0.0
	price := &ModelPlazaReferencePricing{InputPrice: &input, OutputPrice: &output, CacheReadPrice: &zero, CacheWritePrice: &zero, CacheWrite1hPrice: &zero}
	require.NoError(t, settings.SetModelPlazaReferencePricing(ctx, PlatformOpenAI, "manual-client", price))
	pricingCtx, err := settings.withModelPlazaPricing(ctx, PlatformOpenAI, "manual-client")
	require.NoError(t, err)
	tokens := UsageTokens{InputTokens: 1000, OutputTokens: 200, CacheReadTokens: 100, CacheCreationTokens: 500, CacheCreation5mTokens: 200, CacheCreation1hTokens: 300}
	for _, resolver := range []*ModelPricingResolver{nil, NewModelPricingResolver(nil, billing)} {
		cost, err := billing.CalculateCostUnified(CostInput{Ctx: pricingCtx, Model: "mapped-upstream", Tokens: tokens, RateMultiplier: 2, Resolver: resolver})
		require.NoError(t, err)
		require.InDelta(t, 0.0036, cost.TotalCost, 1e-12)
		require.InDelta(t, 0.0072, cost.ActualCost, 1e-12)
		require.Zero(t, cost.CacheCreationCost)
		require.Zero(t, cost.CacheReadCost)
	}
	// Group cards override manual base rates, including explicit free rates.
	resolver := NewModelPricingResolver(nil, billing)
	group := &Group{ID: 10, ModelPricing: []ChannelModelPricing{{Models: []string{"mapped-upstream"}, InputPrice: &zero, OutputPrice: &zero}}}
	cost, err := billing.CalculateCostUnified(CostInput{Ctx: pricingCtx, Model: "mapped-upstream", Tokens: tokens, RateMultiplier: 1, Resolver: resolver, GroupID: &group.ID, Group: group})
	require.NoError(t, err)
	require.Zero(t, cost.TotalCost)
	// Platform isolation and the unscoped catalog must remain intact.
	otherCtx, err := settings.withModelPlazaPricing(ctx, PlatformGrok, "manual-client")
	require.NoError(t, err)
	_, err = billing.CalculateCostUnified(CostInput{Ctx: otherCtx, Model: "manual-client", Tokens: tokens, RateMultiplier: 1})
	require.ErrorIs(t, err, ErrModelPricingUnavailable)
	_, err = billing.GetModelPricing("manual-client")
	require.ErrorIs(t, err, ErrModelPricingUnavailable)
	// Saved prices affect the next request while an in-flight snapshot stays stable.
	require.NoError(t, settings.SetModelPlazaReferencePricing(ctx, PlatformOpenAI, "manual-client", &ModelPlazaReferencePricing{InputPrice: &zero, OutputPrice: &zero}))
	newCtx, err := settings.withModelPlazaPricing(ctx, PlatformOpenAI, "manual-client")
	require.NoError(t, err)
	cost, err = billing.CalculateCostUnified(CostInput{Ctx: newCtx, Model: "manual-client", Tokens: tokens, RateMultiplier: 1})
	require.NoError(t, err)
	require.Zero(t, cost.TotalCost)
	cost, err = billing.CalculateCostUnified(CostInput{Ctx: pricingCtx, Model: "manual-client", Tokens: tokens, RateMultiplier: 1})
	require.NoError(t, err)
	require.InDelta(t, 0.0036, cost.TotalCost, 1e-12)
	require.NoError(t, settings.SetModelPlazaReferencePricing(ctx, PlatformOpenAI, "manual-client", nil))
	clearedCtx, err := settings.withModelPlazaPricing(ctx, PlatformOpenAI, "manual-client")
	require.NoError(t, err)
	_, err = billing.CalculateCostUnified(CostInput{Ctx: clearedCtx, Model: "manual-client", Tokens: tokens, RateMultiplier: 1})
	require.ErrorIs(t, err, ErrModelPricingUnavailable)
}

type modelPlazaUsageReadRepo struct {
	UsageLogRepository
	logs []UsageLog
}

func (r *modelPlazaUsageReadRepo) ListWithFilters(context.Context, pagination.PaginationParams, usagestats.UsageLogFilters) ([]UsageLog, *pagination.PaginationResult, error) {
	return append([]UsageLog(nil), r.logs...), &pagination.PaginationResult{Total: int64(len(r.logs))}, nil
}

func TestModelPlazaHistoricalCostEstimatesPreserveRecordedAmounts(t *testing.T) {
	ctx := context.Background()
	settings := NewSettingService(&panelRateLimitSettingRepo{}, &config.Config{})
	input, output := 2e-6, 8e-6
	require.NoError(t, settings.SetModelPlazaReferencePricing(ctx, PlatformOpenAI, "manual-client", &ModelPlazaReferencePricing{InputPrice: &input, OutputPrice: &output}))
	old := UsageLog{Model: "manual-client", RequestedModel: "manual-client", Account: &Account{Platform: PlatformOpenAI}, InputTokens: 1000, OutputTokens: 200, CacheReadTokens: 100, RateMultiplier: 1.5}
	paid, free, otherPlatform, image, media, cyber, unknownAccount := old, old, old, old, old, old, old
	paid.TotalCost, paid.ActualCost = 0.5, 0.75
	free.RateMultiplier = 0
	otherPlatform.Account = &Account{Platform: PlatformGrok}
	image.ImageCount = 1
	mode := string(BillingModePerRequest)
	media.BillingMode = &mode
	cyber.RequestType = RequestTypeCyberBlocked
	unknownAccount.Account = nil
	repo := &modelPlazaUsageReadRepo{logs: []UsageLog{old, paid, free, otherPlatform, image, media, cyber, unknownAccount}}
	svc := NewUsageService(repo, nil, nil, nil)
	svc.SetModelPlazaPricing(settings, NewBillingService(&config.Config{}, nil))
	logs, _, err := svc.ListWithFilters(ctx, pagination.PaginationParams{}, usagestats.UsageLogFilters{})
	require.NoError(t, err)
	require.NotNil(t, logs[0].CostEstimate)
	require.InDelta(t, 0.0038, logs[0].CostEstimate.TotalCost, 1e-12)
	require.InDelta(t, 0.0057, logs[0].CostEstimate.CostWithMultiplier, 1e-12)
	for i := range logs {
		require.Equal(t, repo.logs[i].TotalCost, logs[i].TotalCost)
		require.Equal(t, repo.logs[i].ActualCost, logs[i].ActualCost)
		require.Nil(t, repo.logs[i].CostEstimate, "read-time estimates cannot mutate stored records")
		if i > 0 {
			require.Nil(t, logs[i].CostEstimate)
		}
	}
	require.NoError(t, settings.SetModelPlazaReferencePricing(ctx, PlatformOpenAI, "manual-client", nil))
	logs, _, err = svc.ListWithFilters(ctx, pagination.PaginationParams{}, usagestats.UsageLogFilters{})
	require.NoError(t, err)
	require.Nil(t, logs[0].CostEstimate)
}
