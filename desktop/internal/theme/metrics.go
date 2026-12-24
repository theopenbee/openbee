package theme

const RadiusControl, RadiusPanel, RadiusSurface, RadiusInset, RadiusPill float32 = 10, 14, 20, 8, 9999

const RadiusBubble, RadiusBubbleJoin, RadiusTile float32 = 16, 6, 12

const minConcentricRadius float32 = 6

func Concentric(outer, padding float32) float32 {
	return max(minConcentricRadius, outer-padding)
}

const (
	ControlSM, ControlMD, ControlLG = 32, 40, 44

	HeaderHeight   = 48
	SidebarWidth   = 280
	SidebarBorder  = 1
	SidebarPad     = 12
	PanelWidth     = 360
	DrawerMaxWidth = 448
	ChatColumnMax  = 768
	DialogWidth    = 440

	SettingsColumnMax = 896

	BreakTwoPane     = 768
	BreakInlinePanel = 1184
	BreakComposer    = 640
)
