package sightline

// Presets 内置示范数据。
var Presets = map[string]Input{
	// 足球场一侧看台：视点取远端边线（无跑道专业足球场），
	// 首排距视点 72m（105m 场地横向一半 + 安全缓冲 + 看台退距），
	// 48 排、排距 0.8m；第 16、32 排后设 1.6m 横走道，
	// 第 33 排（第二道横走道后的第一排）设轮椅席。
	"football-far-touchline": {
		ViewpointY:          0,
		FirstRowFloorY:      0.9,
		FirstRowDistance:    72,
		RowDepth:            0.8,
		RowCount:            48,
		CValue:              0.12,
		EyeHeight:           1.15,
		WheelchairEyeHeight: 1.10,
		MaxRise:             0.45,
		RiseStep:            0.01,
		MaxSegmentRows:      20,
		Aisles: []AisleSpec{
			{AfterRow: 16, Width: 1.6},
			{AfterRow: 32, Width: 1.6},
		},
		WheelchairRows: []int{33},
	},
}
