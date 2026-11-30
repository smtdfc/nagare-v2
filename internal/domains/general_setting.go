package domains

type GeneralSetting struct {
	DefaultChatModel         string
	DefaultChatModelProvider string
	MaxOutputToken           *int

	SummaryModel         string
	SummaryModelProvider string
}

type GeneralSettingUpdate struct {
	DefaultChatModel         *string
	DefaultChatModelProvider *string
	MaxOutputToken           *int

	SummaryModel         *string
	SummaryModelProvider *string
}
