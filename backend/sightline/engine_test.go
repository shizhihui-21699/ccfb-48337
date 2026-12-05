package sightline

import (
	"math"
	"testing"
)

func approx(a, b float64) bool { return math.Abs(a-b) < 2e-3 }

func baseInput() Input {
	return Input{
		ViewpointY: 0, FirstRowFloorY: 0.9, FirstRowDistance: 72,
		RowDepth: 0.8, RowCount: 48, CValue: 0.12,
		EyeHeight: 1.15, WheelchairEyeHeight: 1.10,
		MaxRise: 0.45, RiseStep: 0.01, MaxSegmentRows: 20,
		Aisles: []AisleSpec{
			{AfterRow: 16, Width: 1.6},
			{AfterRow: 32, Width: 1.6},
		},
		WheelchairRows: []int{33},
	}
}

func TestTheoreticalRecurrence(t *testing.T) {
	// 最简情形：等排距，无走道，前 3 排理论眼高与手算一致
	in := Input{
		ViewpointY: 0, FirstRowFloorY: 1.0, FirstRowDistance: 10,
		RowDepth: 1, RowCount: 3, CValue: 0.12, EyeHeight: 1.15,
		WheelchairEyeHeight: 1.10, MaxRise: 1, RiseStep: 0.01, MaxSegmentRows: 20,
	}
	res, err := Calculate(in)
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{2.15, 2.497, 2.8549}
	for i, w := range want {
		if got := res.Rows[i].TheoreticalEyeY; !approx(got, w) {
			t.Errorf("第 %d 排理论眼高 got=%.4f want=%.4f", i+1, got, w)
		}
	}
}

func TestFootballPresetStructure(t *testing.T) {
	in := baseInput()
	res, err := Calculate(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 48 {
		t.Fatalf("排数 = %d", len(res.Rows))
	}
	// 第 2 排理论眼高手算：(2.05+0.12)*72.8/72 = 2.194
	if !approx(res.Rows[1].TheoreticalEyeY, 2.194) {
		t.Errorf("第2排理论眼高 got=%.4f want=2.194", res.Rows[1].TheoreticalEyeY)
	}
	// 等高级坡段内各级抬高相同
	for _, s := range res.Segments {
		for r := s.StartRow; r <= s.EndRow; r++ {
			if r == 1 {
				continue
			}
			if !approx(res.Rows[r-1].RiseFromPrev, s.Rise) {
				t.Errorf("坡段 %d 第 %d 排级高不一致", s.Index, r)
			}
		}
	}
	// 所有正常座位实际 C 不低于标准
	for _, r := range res.Rows {
		if r.Kind == "seat" && r.Index >= 2 && r.ActualC < 0.12-1e-6 {
			t.Errorf("第 %d 排座位 C=%.4f 亏欠", r.Index, r.ActualC)
		}
	}
	// 走道平台标高等于前排踏面
	for _, a := range res.Aisles {
		if !approx(a.FloorY, res.Rows[a.AfterRow-1].FloorY) {
			t.Errorf("第 %d 排后走道平台标高错误", a.AfterRow)
		}
	}
	// 轮椅席：平台与前排同高，单独给出校核
	wc := res.Rows[32]
	if wc.Kind != "wheelchair" || wc.SegmentIndex != 0 {
		t.Fatalf("第33排轮椅席标记错误: %+v", wc)
	}
	if !approx(wc.FloorY, res.Rows[31].FloorY) {
		t.Error("轮椅席平台应与前排同标高")
	}
	if len(wc.Warnings) == 0 {
		t.Log("提示：该参数下轮椅席恰好满足视线，无警告")
	}
	t.Logf("总抬高=%.2fm 末排踏面=%.2fm 全局 minC=%.3fm（第%d排）坡段数=%d",
		res.Summary.TotalRise, res.Summary.HighestFloorY,
		res.Summary.GlobalMinActualC, res.Summary.MinActualCRow,
		res.Summary.SegmentCount)
}

func TestMaxRiseClamp(t *testing.T) {
	// 近视点陡坡：级高需求快速超过上限，必须截断并报告亏欠
	in := Input{
		ViewpointY: 0, FirstRowFloorY: 0.5, FirstRowDistance: 6,
		RowDepth: 0.8, RowCount: 30, CValue: 0.12, EyeHeight: 1.15,
		WheelchairEyeHeight: 1.10, MaxRise: 0.25, RiseStep: 0.01, MaxSegmentRows: 20,
	}
	res, err := Calculate(in)
	if err != nil {
		t.Fatal(err)
	}
	clamped := false
	for _, s := range res.Segments {
		if s.RiseClamped {
			clamped = true
		}
		if s.Rise > 0.25+1e-9 {
			t.Errorf("坡段 %d 级高 %.3f 超过上限", s.Index, s.Rise)
		}
	}
	if !clamped {
		t.Error("近视点陡坡未触发上限截断")
	}
	if res.Summary.DeficientRowCount == 0 {
		t.Error("截断后应有视线亏欠排")
	}
}

func TestAisleBreaksRecursion(t *testing.T) {
	// 同参数，对比有/无走道：走道后排以走道平台为新起点，标高更平缓
	mk := func(aisle bool) *Result {
		in := Input{
			ViewpointY: 0, FirstRowFloorY: 1.0, FirstRowDistance: 20,
			RowDepth: 0.8, RowCount: 12, CValue: 0.12, EyeHeight: 1.15,
			WheelchairEyeHeight: 1.10, MaxRise: 0.45, RiseStep: 0.01, MaxSegmentRows: 20,
		}
		if aisle {
			in.Aisles = []AisleSpec{{AfterRow: 6, Width: 2.0}}
		}
		r, err := Calculate(in)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	withAisle := mk(true)
	noAisle := mk(false)
	// 走道后排的 x 应平移走道宽度
	if !approx(withAisle.Rows[6].X-noAisle.Rows[6].X, 2.0) {
		t.Error("走道未正确平移后排水平距离")
	}
	// 走道打断了等高级坡段
	if withAisle.Segments[0].EndRow != 6 {
		t.Errorf("首坡段应止于第6排，实际止于第%d排", withAisle.Segments[0].EndRow)
	}
}

func TestValidation(t *testing.T) {
	in := baseInput()
	in.RowCount = 0
	if _, err := Calculate(in); err == nil {
		t.Error("排数为 0 应报错")
	}
	in = baseInput()
	in.Aisles = []AisleSpec{{AfterRow: 48, Width: 1}}
	if _, err := Calculate(in); err == nil {
		t.Error("末排之后设走道应报错")
	}
	in = baseInput()
	in.WheelchairRows = []int{99}
	if _, err := Calculate(in); err == nil {
		t.Error("越界轮椅排号应报错")
	}
}

func TestCValueTradeoff(t *testing.T) {
	// C=0.06（错位）相比 C=0.12（对位）总高应明显下降
	build := func(c float64) float64 {
		in := baseInput()
		in.CValue = c
		in.Aisles = nil
		in.WheelchairRows = nil
		r, err := Calculate(in)
		if err != nil {
			t.Fatal(err)
		}
		return r.Summary.TotalRise
	}
	if build(0.06) >= build(0.12) {
		t.Error("C=60mm 方案总高应低于 C=120mm 方案")
	}
}
