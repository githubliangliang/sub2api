package service

import (
	"context"
	"log/slog"
	"time"
)

func (s *UsageService) addModelPlazaCostEstimates(ctx context.Context, logs []UsageLog) {
	if s.modelPlazaSettings == nil || s.billingService == nil || len(logs) == 0 {
		return
	}
	prices, err := s.modelPlazaSettings.modelPlazaPricingSnapshot(ctx)
	if err != nil {
		slog.Warn("usage manual price estimates unavailable", "error", err)
		return
	}
	for i := range logs {
		log := &logs[i]
		log.CostEstimate = nil
		if log.TotalCost != 0 || log.ActualCost != 0 || log.InputCost != 0 || log.OutputCost != 0 ||
			log.CacheReadCost != 0 || log.CacheCreationCost != 0 || log.ImageInputCost != 0 || log.ImageOutputCost != 0 ||
			log.ImageCount > 0 || log.VideoCount > 0 || log.ImageOutputTokens > 0 ||
			log.Account == nil || log.Account.Platform == "" || log.RateMultiplier <= 0 ||
			(log.BillingMode != nil && *log.BillingMode != string(BillingModeToken)) ||
			log.RequestType == RequestTypeCyberBlocked || log.RequestType == RequestTypeLive {
			continue
		}
		scope := modelPlazaPricingContext{
			prices: prices, platform: log.Account.Platform,
			requested: firstNonEmpty(log.RequestedModel, log.Model),
		}
		pricingCtx := context.WithValue(ctx, modelPlazaPricingContextKey{}, scope)
		model := firstNonEmpty(optionalStringValue(log.UpstreamModel), log.Model)
		if modelPlazaPriceFromContext(pricingCtx, model) == nil {
			continue
		}
		cost, err := s.billingService.CalculateCostUnified(CostInput{
			Ctx: pricingCtx, Model: model, PricingAt: time.Now(), RateMultiplier: log.RateMultiplier,
			ServiceTier: optionalStringValue(log.ServiceTier),
			Tokens: UsageTokens{
				InputTokens: log.InputTokens, OutputTokens: log.OutputTokens, ImageInputTokens: log.ImageInputTokens,
				CacheReadTokens: log.CacheReadTokens, CacheCreationTokens: log.CacheCreationTokens,
				CacheCreation5mTokens: log.CacheCreation5mTokens, CacheCreation1hTokens: log.CacheCreation1hTokens,
			},
		})
		if err == nil && cost != nil && cost.ActualCost > 0 {
			log.CostEstimate = &UsageCostEstimate{TotalCost: cost.TotalCost, CostWithMultiplier: cost.ActualCost}
		}
	}
}
