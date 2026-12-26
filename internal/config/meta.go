package config

// MetaInfo holds system and runtime metadata exposed by the metadata endpoint without HTTP wire coupling.
type MetaInfo struct {
	ProductName   string
	Version       string
	DefaultLocale string
	Environment   string
}
