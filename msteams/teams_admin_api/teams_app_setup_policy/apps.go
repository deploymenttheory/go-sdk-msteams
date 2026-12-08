package teamsappsetuppolicy

func NewApp(id string) *App                          { return &App{ID: new(id)} }
func NewPinnedApp(id string, order int64) *PinnedApp { return &PinnedApp{ID: new(id), Order: order} }
func NewCustomizationApp(id, customizationID string) *CustomizationApp {
	return &CustomizationApp{ID: new(id), AdditionalCustomizationID: new(customizationID)}
}
