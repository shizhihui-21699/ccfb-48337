package sightline

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

const eps = 1e-9

// Validate 校验输入并规整走道/轮椅席排序去重。
func Validate(in *Input) error {
	if in.RowCount < 1 {
		return errors.New("排数至少为 1")
	}
	if in.FirstRowDistance <= 0 {
		return errors.New("首排水平距离必须为正")
	}
	if in.RowDepth <= 0 {
		return errors.New("排距必须为正")
	}
	if in.CValue < 0 {
		return errors.New("C 值不能为负")
	}
	if in.EyeHeight <= 0 || in.WheelchairEyeHeight <= 0 {
		return errors.New("眼高必须为正")
	}
	if in.MaxRise <= 0 {
		return errors.New("单级抬高上限必须为正")
	}
	if in.RiseStep <= 0 {
		return errors.New("级高模数必须为正")
	}
	if in.MaxSegmentRows < 1 {
		return errors.New("坡段最大排数至少为 1")
	}
	seen := map[int]bool{}
	for _, a := range in.Aisles {
		if a.AfterRow < 1 || a.AfterRow >= in.RowCount {
			return errors.New("横走道位置必须在第 1 排与末排之间")
		}
		if a.Width <= 0 {
			return errors.New("横走道宽度必须为正")
		}
		if seen[a.AfterRow] {
			return errors.New("同一位置只能设置一条横走道")
		}
		seen[a.AfterRow] = true
	}
	for _, r := range in.WheelchairRows {
		if r < 1 || r > in.RowCount {
			return errors.New("轮椅席排号超出排数范围")
		}
	}
	return nil
}

type irow struct {
	idx    int
	kind   string
	x      float64
	thEye  float64 // 自由递推理论最小眼高
	floor  float64
	eye    float64
	rise   float64
	actual float64
	seg    int
	warn   []string
}

// Calculate 执行完整的逐排视线与坡段计算。
func Calculate(in Input) (*Result, error) {
	if err := Validate(&in); err != nil {
		return nil, err
	}

	sort.Slice(in.Aisles, func(i, j int) bool { return in.Aisles[i].AfterRow < in.Aisles[j].AfterRow })
	wheelSet := map[int]bool{}
	for _, r := range in.WheelchairRows {
		wheelSet[r] = true
	}
	aisleAfter := map[int]float64{} // 第几排之后有走道 -> 走道宽度
	for _, a := range in.Aisles {
		aisleAfter[a.AfterRow] = a.Width
	}

	n := in.RowCount
	rows := make([]irow, n+1) // 1 起算
	for i := 1; i <= n; i++ {
		if wheelSet[i] {
			rows[i].kind = "wheelchair"
		} else {
			rows[i].kind = "seat"
		}
	}

	// ---------- 1. 水平几何 ----------
	cursor := in.FirstRowDistance
	type aisleGeo struct {
		afterRow      int
		width, x0, x1 float64
		floor         float64
	}
	var aisles []aisleGeo
	for i := 1; i <= n; i++ {
		rows[i].idx = i
		rows[i].x = cursor
		cursor += in.RowDepth
		if w, ok := aisleAfter[i]; ok {
			g := aisleGeo{afterRow: i, width: w, x0: cursor}
			cursor += w
			g.x1 = cursor
			aisles = append(aisles, g)
		}
	}

	// ---------- 2. 自由递推理论最小眼高（视点法） ----------
	// 视线自视点出发，穿过前排眼睛上方 C 处后延伸至本排：
	// E_i = (E_{i-1} + C) * x_i / x_{i-1}
	// （视点不在 y=0 时先平移到视点坐标系）
	rows[1].thEye = in.FirstRowFloorY + in.EyeHeight
	for i := 2; i <= n; i++ {
		ratio := rows[i].x / rows[i-1].x
		rows[i].thEye = in.ViewpointY +
			(rows[i-1].thEye-in.ViewpointY+in.CValue)*ratio
	}

	// ---------- 3. 坡段/踏面设计 ----------
	// ref 为最近一个已建成排（实际标高），新排从它起算。
	rows[1].floor = in.FirstRowFloorY
	if rows[1].kind == "wheelchair" {
		rows[1].eye = rows[1].floor + in.WheelchairEyeHeight
	} else {
		rows[1].eye = rows[1].floor + in.EyeHeight
	}

	type segDef struct {
		startRow, endRow int
		rise             float64
		clamped          bool
	}
	var segs []segDef
	segIdx := 0

	ref := &rows[1]
	i := 2
	for i <= n {
		if rows[i].kind == "wheelchair" {
			// 轮椅席：平台不抬高，与前排（或走道平台）同标高
			rows[i].floor = ref.floor
			rows[i].rise = rows[i].floor - rows[ref.idx].floor
			rows[i].eye = rows[i].floor + in.WheelchairEyeHeight
			rows[i].seg = 0
			ref = &rows[i]
			i++
			continue
		}

		// 从 i 开始贪心构建一个等高级坡段。
		// 坡段边界仅按"自由递推所需级高是否超过单级上限"判断；
		// 实际 C 的逐排保证在落位阶段处理。
		segIdx++
		start := i
		end := start
		clamped := false

		for end+1 <= n {
			j := end + 1
			if rows[j].kind == "wheelchair" {
				break // 轮椅席打断坡段
			}
			if _, ok := aisleAfter[end]; ok {
				break // 横走道打断坡段
			}
			if equalRiseNeeded(rows, ref, j, in.EyeHeight) > in.MaxRise+eps {
				clamped = true
				break // 再纳入一排就要突破单级上限：坡段到此为止
			}
			end = j
			if end-start+1 >= in.MaxSegmentRows {
				break // 坡段长度达到疏散/构造上限
			}
		}

		// 初始统一级高：满足末排理论眼高并取整到施工模数，且不得超过硬上限
		rise := math.Min(in.MaxRise, roundUp(equalRiseNeeded(rows, ref, end, in.EyeHeight), in.RiseStep))

		// actualCAt：给定本排踏面标高时，相对前排实际眼高反算的 C
		actualCAt := func(t int, floorY float64) float64 {
			eye := floorY + in.EyeHeight
			return (eye-in.ViewpointY)*rows[t-1].x/rows[t].x -
				(rows[t-1].eye - in.ViewpointY)
		}

		// 落位并逐排校核实际 C；任一排不达标则整段按模数加码，
		// 直到全部满足，或级高撞上单级上限（此时如实保留亏欠）。
		for {
			for t := start; t <= end; t++ {
				f := ref.floor + rise*float64(t-ref.idx)
				rows[t].floor = f
				rows[t].eye = f + in.EyeHeight
				rows[t].rise = rise
				rows[t].seg = segIdx
			}
			bad := -1
			for t := start; t <= end; t++ {
				if actualCAt(t, rows[t].floor) < in.CValue-eps {
					bad = t
					break
				}
			}
			if bad < 0 || rise >= in.MaxRise-eps {
				if bad >= 0 {
					clamped = true // 加码到上限仍有排不满足
				}
				break
			}
			rise = math.Min(in.MaxRise, rise+in.RiseStep)
		}

		labelStart := start
		if start == 2 {
			labelStart = 1 // 首段紧接给定标高的首排，标注时包含首排
		}
		segs = append(segs, segDef{labelStart, end, rise, clamped})
		ref = &rows[end]
		i = end + 1
	}

	// 走道平台标高 = 紧邻前一排踏面标高
	for k := range aisles {
		aisles[k].floor = rows[aisles[k].afterRow].floor
	}

	// ---------- 4. 每排实际 C 值与校核 ----------
	rows[1].actual = 0
	minC := math.Inf(1)
	minCRow := 0
	deficient := 0
	for t := 2; t <= n; t++ {
		// 本排实际眼高反推到前排 x 处，减去前排眼高即为实际 C
		rows[t].actual = (rows[t].eye-in.ViewpointY)*rows[t-1].x/rows[t].x -
			(rows[t-1].eye - in.ViewpointY)
		if rows[t].actual < minC {
			minC = rows[t].actual
			minCRow = t
		}
		if rows[t].actual < in.CValue-eps {
			deficient++
			rows[t].warn = append(rows[t].warn,
				fmt.Sprintf("实际 C=%.3fm 低于标准 %.3fm，亏欠 %.1fmm",
					rows[t].actual, in.CValue,
					(in.CValue-rows[t].actual)*1000))
		}
	}

	// 轮椅席专项校核与建议
	warnCount := 0
	for t := 1; t <= n; t++ {
		if rows[t].kind != "wheelchair" {
			continue
		}
		if t == 1 {
			continue
		}
		if rows[t].actual < in.CValue-eps {
			need := (in.CValue - rows[t].actual) * 1000
			rows[t].warn = append(rows[t].warn,
				fmt.Sprintf("轮椅席视线不足，建议平台整体抬高 %.0fmm（其后各排随之抬高）", need))
		}
	}

	// ---------- 5. 组装输出 ----------
	out := &Result{}
	maxFloor := rows[1].floor
	maxEye := rows[1].eye
	seatCnt, wheelCnt := 0, 0
	for t := 1; t <= n; t++ {
		rr := RowResult{
			Index: t, Kind: rows[t].kind, X: round4(rows[t].x),
			FloorY: round4(rows[t].floor), EyeY: round4(rows[t].eye),
			TheoreticalEyeY: round4(rows[t].thEye),
			RiseFromPrev:    round4(rows[t].rise),
			ActualC:         round4(rows[t].actual),
			SegmentIndex:    rows[t].seg,
		}
		if rows[t].kind == "wheelchair" {
			wheelCnt++
		} else {
			seatCnt++
		}
		if rows[t].floor > maxFloor {
			maxFloor = rows[t].floor
		}
		if rows[t].eye > maxEye {
			maxEye = rows[t].eye
		}
		rr.Warnings = append(rr.Warnings, rows[t].warn...)
		warnCount += len(rows[t].warn)
		out.Rows = append(out.Rows, rr)
	}

	for _, g := range aisles {
		out.Aisles = append(out.Aisles, AisleResult{
			AfterRow: g.afterRow, XStart: round4(g.x0), XEnd: round4(g.x1),
			FloorY: round4(g.floor), Width: g.width,
		})
	}

	// 坡段实际 minC（首段第 1 排无前排，跳过）
	for si, d := range segs {
		sm := math.Inf(1)
		from := d.startRow
		if from < 2 {
			from = 2
		}
		for t := from; t <= d.endRow; t++ {
			if rows[t].actual < sm {
				sm = rows[t].actual
			}
		}
		if math.IsInf(sm, 1) {
			sm = 0
		}
		out.Segments = append(out.Segments, SegmentResult{
			Index: si + 1, StartRow: d.startRow, EndRow: d.endRow,
			RowCount: d.endRow - d.startRow + 1, Rise: round4(d.rise),
			MinActualC: round4(sm), RiseClamped: d.clamped,
		})
	}

	if math.IsInf(minC, 1) {
		minC = 0
	}
	out.Summary = Summary{
		RowCount: n, SeatCount: seatCnt, WheelchairCount: wheelCnt,
		AisleCount: len(aisles), SegmentCount: len(segs),
		FirstRowFloorY: round4(in.FirstRowFloorY),
		HighestFloorY:  round4(maxFloor), HighestEyeY: round4(maxEye),
		TotalRise:        round4(maxFloor - in.FirstRowFloorY),
		GlobalMinActualC: round4(minC), MinActualCRow: minCRow,
		DeficientRowCount: deficient, WarningCount: warnCount,
	}

	// 全局提示
	for _, s := range out.Segments {
		if s.RiseClamped {
			out.Warnings = append(out.Warnings,
				fmt.Sprintf("坡段 %d（第 %d-%d 排）受单级上限约束，建议加大排距、后移首排或降低 C 值标准后复核",
					s.Index, s.StartRow, s.EndRow))
		}
	}
	return out, nil
}

// equalRiseNeeded 求从已建成排 ref 到目标排 j 采用统一级高时，每级所需的最小抬高。
func equalRiseNeeded(rows []irow, ref *irow, j int, eyeHeight float64) float64 {
	risers := float64(j - ref.idx)
	needFloor := rows[j].thEye - eyeHeight
	return (needFloor - ref.floor) / risers
}

func roundUp(v, step float64) float64 {
	if v <= eps {
		return 0
	}
	return math.Ceil(v/step-eps) * step
}

func round4(v float64) float64 {
	return math.Round(v*1e4) / 1e4
}
