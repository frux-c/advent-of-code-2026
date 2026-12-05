package main

import (
	"fmt"
	"math"
)

type Pt struct {
	x, y int
}

type Move struct {
	Pt            *Pt
	dist          float32
	dx, dy, count int // up, down, left and right
}

func (p Pt) String() string {
	return fmt.Sprintf("(%d, %d)", p.x, p.y)
}

func day3_p1() {
	scanner := loadDayFile(3, false)
	/*
		can we solve this mathematically?
		yes (could be a boolean check) yes but we do have to count every square
		say we have x1, y1, x2, y2, x3, y3, x4, y4
		to say its a square
		x1 == x3 && y1 == y2 && x2 == x4 && y3 == y4

		isSquare = x1 == x3 && x2 == x4 &&
		           y1 == y2 && y3 == y4 &&
		           abs(x2 - x1) == abs(y3 - y1) &&
		           x1 != x2
	*/
	// get the coordinates and see if any make squares
	xMap := make(map[int][]*Pt)
	yMap := make(map[int][]*Pt)
	ptLst := make([]*Pt, 0)
	for r := 0; scanner.Scan(); r++ {
		for c, i := range scanner.Text() {
			if i == '#' {
				pt := Pt{x: r, y: c}
				xMap[r] = append(xMap[r], &pt)
				yMap[c] = append(yMap[c], &pt)
				ptLst = append(ptLst, &pt)
			}
		}
		//fmt.Println(arr)
	}
	//fmt.Println("xmap", xMap)
	//fmt.Println("ymap", yMap)
	//fmt.Println("ptlist", ptLst)
	// right, translation map
	dir := map[Pt]Pt{
		// right turns, with x = row (down) and y = col (right)
		{0, 1}:  {1, 0},  // right -> down
		{1, 0}:  {0, -1}, // down  -> left
		{0, -1}: {-1, 0}, // left  -> up
		{-1, 0}: {0, 1},  // up    -> right
	}
	// start search (i think iterative stack based dfs would work here)
	hitCount := 0
	for _, mPt := range ptLst {
		stack := []Move{
			{mPt, 0, 1, -1, 0},
		}
		first := true
		for len(stack) > 0 {
			//peek
			top := stack[len(stack)-1]
			//pop
			stack = stack[:len(stack)-1]

			if top.count == 4 && top.Pt == mPt {
				hitCount++
				continue // don't add any more routes and check others
			} else if top.count == 4 {
				continue
			}
			dxy := dir[Pt{top.dx, top.dy}]
			if top.dx != 0 { // vertical move: same column, compare rows
				for _, pt := range yMap[top.Pt.y] {
					if top.count < 3 && top.Pt == pt {
						continue
					}
					var dist float32 = 0
					currDist := float32(math.Abs(float64(pt.x - top.Pt.x)))
					if first {
						dist = currDist
					} else {
						dist = top.dist
					}
					if currDist != dist {
						continue
					}
					if top.dx == 1 && pt.x > top.Pt.x {
						stack = append(stack, Move{pt, dist, dxy.x, dxy.y, top.count + 1})
					} else if top.dx == -1 && pt.x < top.Pt.x {
						stack = append(stack, Move{pt, dist, dxy.x, dxy.y, top.count + 1})
					}
				}
			} else { // horizontal move: same row, compare columns
				for _, pt := range xMap[top.Pt.x] {
					if top.count < 3 && top.Pt == pt {
						continue
					}
					var dist float32 = 0
					currDist := float32(math.Abs(float64(pt.y - top.Pt.y)))
					if first {
						dist = currDist
					} else {
						dist = top.dist
					}
					if currDist != dist {
						continue
					}
					if top.dy == 1 && pt.y > top.Pt.y {
						stack = append(stack, Move{pt, dist, dxy.x, dxy.y, top.count + 1})
					} else if top.dy == -1 && pt.y < top.Pt.y {
						stack = append(stack, Move{pt, dist, dxy.x, dxy.y, top.count + 1})
					}
				}
			}
			first = false
		}
	}
	fmt.Println(hitCount)
}

func day3_p2() {
	scanner := loadDayFile(3, false)
	/*
		can we solve this mathematically?
		yes (could be a boolean check) yes but we do have to count every square
		say we have x1, y1, x2, y2, x3, y3, x4, y4
		to say its a square
		x1 == x3 && y1 == y2 && x2 == x4 && y3 == y4

		is square we have to use point distance to measure in 2d space
		since the point can be anywhere
	*/
	// get the coordinates and see if any make squares
	ptLst := make([]*Pt, 0)
	for r := 0; scanner.Scan(); r++ {
		for c, i := range scanner.Text() {
			if i == '#' {
				pt := Pt{x: r, y: c}
				ptLst = append(ptLst, &pt)
			}
		}
		//fmt.Println(arr)
	}
	// set of all points for O(1) lookup
	ptSet := make(map[Pt]bool, len(ptLst))
	for _, p := range ptLst {
		ptSet[*p] = true
	}

	hitCount := 0
	for _, p := range ptLst {
		for _, q := range ptLst {
			if p == q {
				continue
			}
			dx, dy := q.x-p.x, q.y-p.y
			r := Pt{q.x - dy, q.y + dx} // q + v rotated 90°
			s := Pt{p.x - dy, p.y + dx} // p + v rotated 90°
			if ptSet[r] && ptSet[s] {
				hitCount++
			}
		}
	}
	hitCount /= 4
	fmt.Println(hitCount)
}
