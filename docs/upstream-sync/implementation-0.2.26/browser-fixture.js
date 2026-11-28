import { createApp, h, ref } from "vue"
import { createPinia } from "pinia"
import i18n, { initI18n } from "/src/i18n/index.ts"
import HelpTooltip from "/src/components/common/HelpTooltip.vue"
import UsageProgressBar from "/src/components/account/UsageProgressBar.vue"
import UsageStatsCards from "/src/components/admin/usage/UsageStatsCards.vue"
import UsageTable from "/src/components/admin/usage/UsageTable.vue"
import OpsErrorDetailModal from "/src/views/admin/ops/components/OpsErrorDetailModal.vue"
import "/src/style.css"
const long = "LONG".repeat(240)
const show = ref(true)
const ops = ref(false)
const kind = ref("request")
const Fixture = {
  setup() {
    return () => h("div", [
      ...["top-left", "top-right", "bottom-left", "bottom-right"].map(edge => h("div", {
        style: `position:fixed;${edge.startsWith("top") ? "top:1px" : "bottom:1px"};${edge.endsWith("left") ? "left:1px" : "right:1px"}`,
      }, [show.value ? h(HelpTooltip, { "data-testid": edge, widthClass: "w-max", content: long }) : null])),
      h("button", { "data-testid": "remove", onClick: () => { show.value = false } }, "Remove"),
      h("div", { "data-testid": "quota", style: "max-width:230px" }, [
        h(UsageProgressBar, { label: "Gemini 3 Pro Long Label", utilization: 0.1234, precisePercent: true, color: "indigo" }),
        h(UsageProgressBar, { label: "Gemini 3 Image", utilization: 99.999, precisePercent: true, color: "emerald" }),
      ]),
      h("div", { "data-testid": "scroller", style: "height:140px;overflow:auto;margin-top:180px" }, [
        h("div", { style: "margin-top:100px" }, [h(HelpTooltip, {
          "data-testid": "nested", content: "Click content", trigger: "click",
        }, { trigger: () => h("button", { type: "button" }, "Nested") })]),
        h("div", { style: "height:400px" }),
      ]),
      h(UsageStatsCards, { stats: { total_cache_tokens: 34, total_cache_creation_tokens: 12, total_cache_read_tokens: 22 } }),
      h(UsageTable, {
        data: [{
          id: 71, request_id: "port026-usage", model: "gpt-image-2", created_at: "2026-11-28T12:00:00Z",
          input_tokens: 50, output_tokens: 100, cache_creation_tokens: 0, cache_read_tokens: 0, cache_creation_5m_tokens: 0, cache_creation_1h_tokens: 0,
          image_count: 1, billing_mode: "image", total_cost: 0.4, actual_cost: 0.4, rate_multiplier: 0, account_rate_multiplier: 1,
        }],
        columns: [{ key: "tokens", label: "Tokens" }, { key: "cost", label: "Cost" }],
      }),
      ...["request", "upstream"].map(type => h("button", {
        "data-testid": `ops-${type}`, onClick: () => { kind.value = type; ops.value = true },
      }, type)),
      h(OpsErrorDetailModal, {
        show: ops.value, errorId: 12, errorType: kind.value, backToList: true,
        "onUpdate:show": value => { ops.value = value },
      }),
    ])
  }
}
await initI18n()
createApp(Fixture).use(createPinia()).use(i18n).mount("#app")
