package service

import (
	"context"
	"time"
)

type modelPlazaPricingContextKey struct{}

type modelPlazaPricingContext struct {
	prices    map[string]*ModelPlazaReferencePricing
	platform  string
	requested string
}

func (s *SettingService) withModelPlazaPricing(ctx context.Context, platform, requested string) (context.Context, error) {
	if s == nil || platform == "" {
		return ctx, nil
	}
	// Recording may run after the request disconnects; keep the billing read bounded.
	loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	prices, err := s.modelPlazaPricingSnapshot(loadCtx)
	if err != nil {
		return ctx, err
	}
	return context.WithValue(ctx, modelPlazaPricingContextKey{}, modelPlazaPricingContext{
		prices: prices, platform: platform, requested: requested,
	}), nil
}

func modelPlazaPriceFromContext(ctx context.Context, model string) *ModelPlazaReferencePricing {
	if ctx == nil {
		return nil
	}
	scope, ok := ctx.Value(modelPlazaPricingContextKey{}).(modelPlazaPricingContext)
	if !ok {
		return nil
	}
	// Prices are configured against the client ID, so account model mappings must
	// not hide the requested model's explicit price.
	if price := scope.prices[modelPlazaReferencePricingKey(scope.platform, scope.requested)]; price != nil {
		return price
	}
	return scope.prices[modelPlazaReferencePricingKey(scope.platform, model)]
}

func (s *BillingService) modelPricingForContext(ctx context.Context, model string, at time.Time) (*ModelPricing, error) {
	base, err := s.getModelPricingAt(model, at)
	manual := modelPlazaPriceFromContext(ctx, model)
	if manual == nil {
		return base, err
	}
	pricing := &ModelPricing{}
	if base != nil {
		*pricing = *base
	}
	pricing.InputPricePerToken = *manual.InputPrice
	pricing.OutputPricePerToken = *manual.OutputPrice
	// Missing cache prices inherit an existing card; an unknown model uses its
	// input price. Explicit zero always remains free.
	if base == nil {
		pricing.CacheReadPricePerToken = *manual.InputPrice
		pricing.CacheCreationPricePerToken = *manual.InputPrice
		pricing.CacheCreation5mPrice = *manual.InputPrice
		pricing.CacheCreation1hPrice = *manual.InputPrice
	}
	if manual.CacheReadPrice != nil {
		pricing.CacheReadPricePerToken = *manual.CacheReadPrice
	}
	applyChannelCacheWriteTTLPrices(pricing, manual.CacheWritePrice, manual.CacheWrite1hPrice)
	pricing.CacheCreationPriceExplicit = true
	// Fast/Flex keep their existing tier multipliers rather than inheriting stale
	// absolute priority rates from the unmodified catalog card.
	pricing.InputPricePerTokenPriority = 0
	pricing.OutputPricePerTokenPriority = 0
	pricing.CacheReadPricePerTokenPriority = 0
	pricing.CacheCreationPricePerTokenPriority = 0
	return s.applyModelSpecificPricingPolicy(model, pricing, at), nil
}
