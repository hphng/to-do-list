package command

const (
	ColorReset  = "\033[0m"
	ColorBold   = "\033[1m"
	ColorBlack  = "\033[30m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorGray   = "\033[90m"
	BgGreen     = "\033[42m"
	BgWhite     = "\033[47m"
)

// unexported aliases used within the package
const (
	colorReset  = ColorReset
	colorBold   = ColorBold
	colorBlack  = ColorBlack
	colorRed    = ColorRed
	colorGreen  = ColorGreen
	colorYellow = ColorYellow
	colorBlue   = ColorBlue
	colorGray   = ColorGray
	bgGreen     = BgGreen
	bgWhite     = BgWhite
)
