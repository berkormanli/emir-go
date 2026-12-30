package tui

// Insets represents spacing on each side of a box (in terminal cells).
type Insets struct {
	Top    int
	Right  int
	Bottom int
	Left   int
}

// InsetsAll creates uniform Insets for all four sides.
func InsetsAll(n int) Insets {
	if n < 0 {
		n = 0
	}
	return Insets{Top: n, Right: n, Bottom: n, Left: n}
}

// InsetsVH creates vertical/horizontal Insets.
func InsetsVH(vertical, horizontal int) Insets {
	if vertical < 0 {
		vertical = 0
	}
	if horizontal < 0 {
		horizontal = 0
	}
	return Insets{Top: vertical, Right: horizontal, Bottom: vertical, Left: horizontal}
}

// Alignment controls alignment within a container or cell.
type Alignment string

const (
	AlignStart   Alignment = "start"
	AlignCenter  Alignment = "center"
	AlignEnd     Alignment = "end"
	AlignStretch Alignment = "stretch"
)

// FlexDirection specifies the main axis of a Flex container.
type FlexDirection string

const (
	FlexRow           FlexDirection = "row"
	FlexColumn        FlexDirection = "column"
	FlexRowReverse    FlexDirection = "row-reverse"
	FlexColumnReverse FlexDirection = "column-reverse"
)

// JustifyContent distributes space along a Flex container's main axis.
type JustifyContent string

const (
	JustifyStart        JustifyContent = "start"
	JustifyCenter       JustifyContent = "center"
	JustifyEnd          JustifyContent = "end"
	JustifySpaceBetween JustifyContent = "space-between"
	JustifySpaceAround  JustifyContent = "space-around"
	JustifySpaceEvenly  JustifyContent = "space-evenly"
)

// AlignItems aligns children along a Flex container's cross axis.
type AlignItems string

const (
	AlignItemsStart    AlignItems = "start"
	AlignItemsCenter   AlignItems = "center"
	AlignItemsEnd      AlignItems = "end"
	AlignItemsStretch  AlignItems = "stretch"
	AlignItemsBaseline AlignItems = "baseline"
	AlignItemsAuto     AlignItems = "auto"
)

// FlexWrap controls whether Flex items wrap onto multiple lines.
type FlexWrap string

const (
	FlexNoWrap      FlexWrap = "nowrap"
	FlexWrapItems   FlexWrap = "wrap"
	FlexWrapReverse FlexWrap = "wrap-reverse"
)
