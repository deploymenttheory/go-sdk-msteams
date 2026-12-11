package client

// These commands use parameterized resource helpers, so their contracts are
// recorded explicitly alongside the generated command contracts.
var adminProtocolCodes = map[string][]int{
	"POST Move-CsInternalHelper":                              {200},
	"POST New-CsBatchTeamsDeployment":                         {202},
	"PATCH Update-M365TeamsApp":                               {200, 202, 204},
	"PATCH Update-M365UnifiedTenantSettings":                  {200, 202, 204},
	"PUT Update-M365UnifiedCustomPendingApp":                  {200, 202, 204},
	"POST New-CsCloudCallDataConnectionModern_New":            {200},
	"PUT Set-CsTeamsSettingsCustomApp":                        {204},
	"PUT Set-CsTeamsSettingsCustomApp_SetExpanded":            {204},
	"POST New-CsSdgBulkSignInRequest":                         {200},
	"POST New-CsSdgDeviceTaggingRequest":                      {200},
	"POST New-CsSdgDeviceTransferRequest":                     {200},
	"POST New-CsConfiguration":                                {201},
	"PUT Set-CsConfiguration":                                 {204},
	"POST Move-CsAvsTenantPartition":                          {207},
	"DELETE Remove-CsTeamsShiftsConnection":                   {200, 204},
	"DELETE Remove-CsTeamsShiftsConnectionInstance":           {204},
	"DELETE Remove-CsMainlineAttendantQuestionAnswerFlow":     {200, 204},
	"DELETE Remove-CsMainlineAttendantAppointmentBookingFlow": {200, 204},
	"DELETE Remove-CsMainlineAttendantSpamDetectionTemplate":  {200, 204},
	"DELETE Remove-CsAutoRecordingTemplate":                   {200, 204},
	"DELETE Remove-CsComplianceRecordingForCallQueueTemplate": {200, 204},
	"DELETE Remove-CsSharedCallHistoryTemplate":               {200, 204},
	"DELETE Remove-CsSharedVoicemailTriageSettingsTemplate":   {200, 204},
	"DELETE Remove-CsTagsTemplate":                            {200, 204},
}
