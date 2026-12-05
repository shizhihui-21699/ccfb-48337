package sightline

// AisleSpec 描述一条横走道：位于第 AfterRow 排之后，宽度 Width（米）。
type AisleSpec struct {
	AfterRow int     `json:"afterRow"`
	Width    float64 `json:"width"`
}

// Input 为看台剖面视线计算的全部输入参数。
// 坐标约定：视点位于 x=0，水平向右为看台方向，y 为标高（场地为 0）。
type Input struct {
	// 视点
	ViewpointY float64 `json:"viewpointY"` // 视点标高（m），场地平面取 0

	// 首排
	FirstRowFloorY   float64 `json:"firstRowFloorY"`   // 首排踏面标高（m）
	FirstRowDistance float64 `json:"firstRowDistance"` // 首排眼睛距视点的水平距离（m）

	// 排布置
	RowDepth float64 `json:"rowDepth"` // 排距（m，每排进深）
	RowCount int     `json:"rowCount"` // 总排数

	// 视线标准
	CValue              float64 `json:"cValue"`              // 视线升高差 C（m），对位 0.12 / 错位 0.06
	EyeHeight           float64 `json:"eyeHeight"`           // 坐姿眼睛距踏面高度（m），规范常用 1.15
	WheelchairEyeHeight float64 `json:"wheelchairEyeHeight"` // 轮椅坐姿眼高（m），常用 1.10

	// 台阶/坡段控制
	MaxRise        float64 `json:"maxRise"`        // 单级台阶抬高硬上限（m）
	RiseStep       float64 `json:"riseStep"`       // 同级高模数（m），施工取整，常用 0.01
	MaxSegmentRows int     `json:"maxSegmentRows"` // 单个坡段最大排数（横走道/疏散约束）

	// 特殊布置
	Aisles         []AisleSpec `json:"aisles"`         // 横走道
	WheelchairRows []int       `json:"wheelchairRows"` // 轮椅席所在排号（1 起算）
}

// RowResult 单排计算结果。
type RowResult struct {
	Index           int      `json:"index"`
	Kind            string   `json:"kind"` // seat | wheelchair
	X               float64  `json:"x"`    // 眼睛距视点水平距离（m）
	FloorY          float64  `json:"floorY"`
	EyeY            float64  `json:"eyeY"`
	TheoreticalEyeY float64  `json:"theoreticalEyeY"` // 自由递推所需的最小眼高
	RiseFromPrev    float64  `json:"riseFromPrev"`    // 相对前一排踏面的抬高（首排为 0）
	ActualC         float64  `json:"actualC"`         // 相对前排眼睛的实际视线高差（m），首排为 0
	SegmentIndex    int      `json:"segmentIndex"`    // 所属坡段（轮椅席为 0）
	Warnings        []string `json:"warnings"`
}

// AisleResult 横走道几何结果。
type AisleResult struct {
	AfterRow int     `json:"afterRow"`
	XStart   float64 `json:"xStart"`
	XEnd     float64 `json:"xEnd"`
	FloorY   float64 `json:"floorY"` // 平台标高，取前排踏面标高
	Width    float64 `json:"width"`
}

// SegmentResult 坡段结果。
type SegmentResult struct {
	Index       int     `json:"index"`
	StartRow    int     `json:"startRow"`
	EndRow      int     `json:"endRow"`
	RowCount    int     `json:"rowCount"`
	Rise        float64 `json:"rise"` // 统一级高（m）
	MinActualC  float64 `json:"minActualC"`
	RiseClamped bool    `json:"riseClamped"` // 因 maxRise 截断而视线亏欠
}

// Summary 总体指标。
type Summary struct {
	RowCount          int     `json:"rowCount"`
	SeatCount         int     `json:"seatCount"`
	WheelchairCount   int     `json:"wheelchairCount"`
	AisleCount        int     `json:"aisleCount"`
	SegmentCount      int     `json:"segmentCount"`
	FirstRowFloorY    float64 `json:"firstRowFloorY"`
	HighestFloorY     float64 `json:"highestFloorY"`
	HighestEyeY       float64 `json:"highestEyeY"`
	TotalRise         float64 `json:"totalRise"` // 末排踏面 - 首排踏面
	GlobalMinActualC  float64 `json:"globalMinActualC"`
	MinActualCRow     int     `json:"minActualCRow"`
	DeficientRowCount int     `json:"deficientRowCount"`
	WarningCount      int     `json:"warningCount"`
}

// Result 计算结果总装。
type Result struct {
	Rows     []RowResult     `json:"rows"`
	Aisles   []AisleResult   `json:"aisles"`
	Segments []SegmentResult `json:"segments"`
	Summary  Summary         `json:"summary"`
	Warnings []string        `json:"warnings"`
}
