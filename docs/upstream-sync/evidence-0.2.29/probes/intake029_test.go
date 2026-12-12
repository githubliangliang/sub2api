//go:build unit
package service
import (
 "testing"
"context"
 "time"
 "github.com/Wei-Shaw/sub2api/internal/pkg/openai"
 "github.com/stretchr/testify/require"
 "github.com/tidwall/gjson"
)
func TestIntake029AstraCatalog(t *testing.T) { require.Contains(t, openai.DefaultModelIDs(), "gpt-6.3-astra") }
func TestIntake029AstraEffort(t *testing.T) { require.Error(t, validateGPT61RawEffort([]byte(`{"reasoning":{"effort":"none"}}`),"gpt-6.3-astra")) }
func TestIntake029AstraSampling(t *testing.T) {
 b,_,err:=normalizeGPT6ResponsesSampling([]byte(`{"temperature":0.7,"top_p":0.9}`),"gpt-6.3-astra"); require.NoError(t,err); require.False(t,gjson.GetBytes(b,"temperature").Exists())
}
func TestIntake029PersistentPolicy(t *testing.T) {
 _,_,err:=ApplyOpenAIReasoningEffortPolicy([]byte(`{"model":"gpt-6.3-astra","reasoning":{"experimental":{"persistent":{"deadline":"24h"}}}}`),"high",nil,ReasoningEffortOverLimitDeny);require.Error(t,err)
}
func TestIntake029ActiveUpdatePolicy(t *testing.T) {
 _,_,err:=ApplyOpenAIReasoningEffortPolicy([]byte(`{"model":"gpt-6.2-astra","input":[{"type":"configuration_update","reasoning":{"effort":"max"}}]}`),"high",nil,ReasoningEffortOverLimitDeny);require.Error(t,err)
}
func TestIntake029UnknownModelMax(t *testing.T) { require.Equal(t,"max",normalizeOpenAIReasoningEffortForModel("max","custom-next-model")) }
func TestIntake029MappedCooldown(t *testing.T) {
 a:= &Account{Platform:PlatformOpenAI,Type:AccountTypeOAuth,Credentials:map[string]any{"model_mapping":map[string]any{"alias":"openai/gpt-6.2-astra"}}}
 now:=time.Now();setAccountModelRateLimitSnapshot(a,"gpt-6.2-astra",now.Add(time.Minute),"overload",now)
 require.True(t,a.isModelRateLimitedWithContext(context.Background(),"alias"))
}
func TestIntake029CooldownControl(t *testing.T) {
 a:= &Account{Platform:PlatformOpenAI,Type:AccountTypeOAuth,Credentials:map[string]any{"model_mapping":map[string]any{"alias":"gpt-6.2-astra"}}}
 now:=time.Now();setAccountModelRateLimitSnapshot(a,"gpt-6.2-astra",now.Add(time.Minute),"overload",now)
 require.True(t,a.isModelRateLimitedWithContext(context.Background(),"alias"));require.False(t,a.isModelRateLimitedWithContext(context.Background(),"gpt-6.2-sol"))
}
