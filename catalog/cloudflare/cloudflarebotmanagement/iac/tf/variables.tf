variable "metadata" {
  description = "Catalog object metadata"
  type = object({
    name        = string
    id          = optional(string, "")
    org         = optional(string, "")
    env         = optional(string, "")
    labels      = optional(map(string), {})
    annotations = optional(map(string), {})
    tags        = optional(list(string), [])
  })
}

variable "spec" {
  description = "CloudflareBotManagement specification"
  type = object({
    zone_id                         = string
    fight_mode                      = optional(bool)
    sbfm_definitely_automated       = optional(string)
    sbfm_likely_automated           = optional(string)
    sbfm_verified_bots              = optional(string)
    sbfm_static_resource_protection = optional(bool)
    optimize_wordpress              = optional(bool)
    auto_update_model               = optional(bool)
    suppress_session_score          = optional(bool)
    enable_js                       = optional(bool)
    bm_cookie_enabled               = optional(bool)
    ai_bots_protection              = optional(string)
    crawler_protection              = optional(string)
    content_bots_protection         = optional(string)
    cf_robots_variant               = optional(string)
    is_robots_txt_managed           = optional(bool, false)
    ai_agents = optional(object({
      anthropic_agent = optional(string)
      google_agent    = optional(string)
      instinct        = optional(string)
      muse            = optional(string)
      openai_agent    = optional(string)
    }))
    ai_training                 = optional(string)
    ai_user                     = optional(string)
    aisearch                    = optional(string)
    bot_preference_sync_enabled = optional(bool)
    jsd_api_results_enabled     = optional(bool)
    ai_bots_migration_opt_out   = optional(bool, false)
  })
}