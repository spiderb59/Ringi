# Twelve-Factor Env Config and Viper Rejection

## Why Viper Is Rejected as Default

- **Global singleton (`viper.GetString`)**: Encourages hidden dependencies across packages.
- **Silent key mangling**: Case-insensitive flattening masks typos in nested YAML/env overrides.
- **Overkill for containers**: 12-factor containers receive flat environment variables, not layered config files.

## Sources

- The Twelve-Factor App: Config (`12factor.net/config`)
- `docs/decisions.md` (D8)
