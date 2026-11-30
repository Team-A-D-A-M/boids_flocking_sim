package simulation

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// MapNone, MapObstacles, and MapMaze identify the available simulation maps.
const (
	MapNone = iota
	MapObstacles
	MapMaze
)

// NO_MAPS is the number of available simulation maps.
const NO_MAPS = 3

// Obstacle describes a circular obstacle by its center and radius.
type Obstacle struct {
	Position rl.Vector2
	Radius   float32
}

// RectObstacle describes a rectangular obstacle by its bounds.
type RectObstacle struct {
	Bounds rl.Rectangle
}

// CurrentMap is the map currently used for drawing and collision handling.
var CurrentMap = MapNone

// ToggleMap advances to the next map and moves boids out of any newly placed walls.
func ToggleMap() {
	CurrentMap = (CurrentMap + 1) % NO_MAPS

	// When a map appears, push boids out of any newly occupied walls.
	if CurrentMap != MapNone {
		for _, b := range Boids {
			ResolveObstacleCollision(b, b.Position)
		}
	}
}

// GetMapName returns the display name of the current map.
func GetMapName() string {
	switch CurrentMap {
	case MapNone:
		return "MAP 0 - NONE"
	case MapObstacles:
		return "MAP 1 - OBSTACLES"
	case MapMaze:
		return "MAP 2 - MAZE"
	default:
		return "UNKNOWN MAP"
	}
}

// Obstacles contains the circular obstacles used by the obstacle map.
var Obstacles = []Obstacle{
	{Position: rl.Vector2{X: 230, Y: 170}, Radius: 42},
	{Position: rl.Vector2{X: 430, Y: 190}, Radius: 32},
	{Position: rl.Vector2{X: 830, Y: 155}, Radius: 48},
	{Position: rl.Vector2{X: 930, Y: 390}, Radius: 42},
	{Position: rl.Vector2{X: 300, Y: 570}, Radius: 38},
	{Position: rl.Vector2{X: 710, Y: 590}, Radius: 34},
}

// RectObstacles contains the rectangular obstacles used by the obstacle map.
var RectObstacles = []RectObstacle{
	{Bounds: rl.Rectangle{X: 550, Y: 100, Width: 150, Height: 35}},
	{Bounds: rl.Rectangle{X: 100, Y: 360, Width: 180, Height: 35}},
	{Bounds: rl.Rectangle{X: 650, Y: 420, Width: 140, Height: 40}},
}

// MazeObstacles contains the rectangular walls that form the maze map.
var MazeObstacles = []RectObstacle{
	// Outer frame, with intentional entrances/exits.
	{Bounds: rl.Rectangle{X: 95, Y: 65, Width: 350, Height: 24}},   // top left
	{Bounds: rl.Rectangle{X: 565, Y: 65, Width: 440, Height: 24}},  // top right
	{Bounds: rl.Rectangle{X: 95, Y: 89, Width: 24, Height: 522}},   // left side
	{Bounds: rl.Rectangle{X: 981, Y: 89, Width: 24, Height: 522}},  // right side
	{Bounds: rl.Rectangle{X: 95, Y: 611, Width: 510, Height: 24}},  // bottom left
	{Bounds: rl.Rectangle{X: 725, Y: 611, Width: 280, Height: 24}}, // bottom right

	// Two long, alternating barriers create a wide winding route.
	{Bounds: rl.Rectangle{X: 119, Y: 240, Width: 670, Height: 24}}, // right opening: 192px
	{Bounds: rl.Rectangle{X: 310, Y: 434, Width: 671, Height: 24}}, // left opening: 191px

	// Short right-angle branches add interest without blocking passages.
	// All branches join flush with their parent wall.
	{Bounds: rl.Rectangle{X: 260, Y: 89, Width: 24, Height: 40}},
	{Bounds: rl.Rectangle{X: 690, Y: 89, Width: 24, Height: 40}},
	{Bounds: rl.Rectangle{X: 380, Y: 264, Width: 24, Height: 55}},
	{Bounds: rl.Rectangle{X: 600, Y: 264, Width: 24, Height: 50}},
	{Bounds: rl.Rectangle{X: 500, Y: 382, Width: 24, Height: 52}},
	{Bounds: rl.Rectangle{X: 770, Y: 382, Width: 24, Height: 52}},
	{Bounds: rl.Rectangle{X: 365, Y: 564, Width: 24, Height: 47}},
	{Bounds: rl.Rectangle{X: 850, Y: 564, Width: 24, Height: 47}},
}

// activeRects returns the rectangular obstacles to check on the current map.
func activeRects() []RectObstacle {
	switch CurrentMap {
	case MapObstacles:
		return RectObstacles
	case MapMaze:
		return MazeObstacles
	default:
		return nil
	}
}

// DrawObstacles draws the obstacles for the currently selected map.
func DrawObstacles() {
	switch CurrentMap {
	case MapNone:
		return
	case MapObstacles:
		for _, obstacle := range Obstacles {
			rl.DrawCircleV(obstacle.Position, obstacle.Radius, rl.Gray)
			rl.DrawCircleLines(int32(obstacle.Position.X), int32(obstacle.Position.Y), obstacle.Radius, rl.DarkGray)
		}
		for _, obstacle := range RectObstacles {
			rl.DrawRectangleRec(obstacle.Bounds, rl.Gray)
			rect := obstacle.Bounds
			rl.DrawRectangleLines(int32(rect.X), int32(rect.Y), int32(rect.Width), int32(rect.Height), rl.Black)
		}
	case MapMaze:
		drawMaze()
	}
}

// drawMaze draws the maze walls, shadows, highlights, and IN and OUT labels.
func drawMaze() {
	// Draw ALL shadows first, then ALL walls, so connected joints look solid.
	shadow := rl.Color{R: 15, G: 23, B: 38, A: 165}
	wall := rl.Color{R: 65, G: 86, B: 115, A: 255}
	edge := rl.Color{R: 99, G: 125, B: 157, A: 255}

	for _, obstacle := range MazeObstacles {
		rect := obstacle.Bounds
		rl.DrawRectangleRec(rl.Rectangle{
			X: rect.X + 4, Y: rect.Y + 5, Width: rect.Width, Height: rect.Height,
		}, shadow)
	}
	for _, obstacle := range MazeObstacles {
		rl.DrawRectangleRec(obstacle.Bounds, wall)
	}
	// A restrained 2px highlight gives the walls some depth.
	for _, obstacle := range MazeObstacles {
		rect := obstacle.Bounds
		rl.DrawRectangleRec(rl.Rectangle{
			X: rect.X, Y: rect.Y, Width: rect.Width, Height: 2,
		}, edge)
	}

	// Subtle labels indicate the two deliberate gaps in the frame.
	rl.DrawText("IN", 493, 45, 15, rl.LightGray)
	rl.DrawText("OUT", 647, 645, 15, rl.LightGray)
}

// unit returns a vector of length 1 pointing in the same direction as a.
// If a is nearly zero, it returns a vector pointing right.
func unit(vec rl.Vector2) rl.Vector2 {
	if vec.Length() < 0.0001 {
		return rl.Vector2{X: 1}
	}
	return rl.Vector2Normalize(vec)
}

// closestRect finds the closest point on or inside the rectangle to pos.
// If pos is already inside, it returns pos.
func closestRect(pos rl.Vector2, rect rl.Rectangle) rl.Vector2 {
	min := rl.Vector2{X: rect.X, Y: rect.Y}
	max := rl.Vector2{X: rect.X + rect.Width, Y: rect.Y + rect.Height}
	return rl.Vector2Clamp(pos, min, max)
}

// circleSurface returns the direction pointing out of the circle and the distance to its edge.
// The distance is negative if pos is inside the circle.
func circleSurface(pos rl.Vector2, obstacle Obstacle) (rl.Vector2, float32) {
	offset := rl.Vector2Subtract(pos, obstacle.Position)
	distance := offset.Length()
	return unit(offset), distance - obstacle.Radius
}

// rectSurface returns the direction pointing out of the rectangle and the distance to its edge.
// The distance is negative if pos is inside the rectangle.
func rectSurface(pos rl.Vector2, rect rl.Rectangle) (rl.Vector2, float32) {
	nearestPt := closestRect(pos, rect)
	offset := rl.Vector2Subtract(pos, nearestPt)
	dist := offset.Length()

	// if outside rect
	if dist > 0.0001 {
		return rl.Vector2Scale(offset, 1/dist), dist
	}

	// distances to escape rect
	left := pos.X - rect.X
	right := rect.X + rect.Width - pos.X
	top := pos.Y - rect.Y
	bottom := rect.Y + rect.Height - pos.Y

	bestDist := left
	dir := rl.Vector2{X: -1}
	if right < bestDist {
		bestDist = right
		dir = rl.Vector2{X: 1}
	}
	if top < bestDist {
		bestDist = top
		dir = rl.Vector2{Y: -1}
	}
	if bottom < bestDist {
		bestDist = bottom
		dir = rl.Vector2{Y: 1}
	}
	return dir, -bestDist
}

// nearestSurface checks the obstacles on the current map and returns the
// smallest signed distance and its outward direction. Negative distances
// mean pos is inside an obstacle and take priority over positive distances.
func nearestSurface(pos rl.Vector2) (rl.Vector2, float32) {
	if CurrentMap == MapNone {
		return rl.Vector2Zero(), float32(math.MaxFloat32)
	}

	best := float32(math.MaxFloat32)
	normal := rl.Vector2{X: 1}
	if CurrentMap == MapObstacles {
		for _, obstacle := range Obstacles {
			dir, dist := circleSurface(pos, obstacle)
			if dist < best {
				best, normal = dist, dir
			}
		}
	}
	for _, obstacle := range activeRects() {
		dir, dist := rectSurface(pos, obstacle.Bounds)
		if dist < best {
			best, normal = dist, dir
		}
	}
	return normal, best
}

// obstacleAvoidance checks ahead of the boid and returns steering to guide it around obstacles.
func obstacleAvoidance(b *Boid) rl.Vector2 {
	if CurrentMap == MapNone {
		return rl.Vector2Zero()
	}

	speed := b.Velocity.Length()
	if speed < 0.001 {
		return rl.Vector2Zero()
	}
	dir := unit(b.Velocity)
	look := rl.Clamp(speed*0.18, 35, 115)
	best := float32(math.MaxFloat32)
	normal := rl.Vector2Zero()
	at := float32(0)

	for i := 0; i <= 12; i++ {
		t := float32(i) / 12
		point := rl.Vector2Add(b.Position, rl.Vector2Scale(dir, look*t))
		n, d := nearestSurface(point)
		if d < best {
			best, normal, at = d, n, t
		}
	}
	if best > 22 {
		return rl.Vector2Zero()
	}

	// Slide alongside a wall instead of always turning straight backwards.
	tangent := rl.Vector2{X: -normal.Y, Y: normal.X}
	if rl.Vector2DotProduct(tangent, dir) < 0 {
		tangent = rl.Vector2Scale(tangent, -1)
	}
	urgency := rl.Clamp((22-best)/42, 0, 1)
	desired := rl.Vector2Add(rl.Vector2Scale(tangent, 0.75), rl.Vector2Scale(normal, 0.25+0.6*urgency))
	if at == 0 && best < 8 {
		desired = rl.Vector2Add(desired, rl.Vector2Scale(normal, 1.2))
	}
	return rl.Vector2Scale(rl.Vector2Subtract(rl.Vector2Scale(unit(desired), MaxSpeed), b.Velocity), urgency)
}

// ResolveObstacleCollision checks the boid's movement in small steps.
// If the boid gets too close to a wall, it pushes the boid away and removes
// the part of its movement that points into the wall.
func ResolveObstacleCollision(b *Boid, previous rl.Vector2) {
	if CurrentMap == MapNone {
		return
	}
	const margin float32 = 7
	delta := rl.Vector2Subtract(b.Position, previous)
	distance := delta.Length()
	steps := int(math.Ceil(float64(distance / 4)))
	if steps < 1 {
		steps = 1
	}
	if steps > 256 {
		steps = 256
	}
	pos := previous

	// A map switch can create a wall at a boid's old position.
	for j := 0; j < 8; j++ {
		normal, dist := nearestSurface(pos)
		if dist >= margin {
			break
		}
		pos = rl.Vector2Add(pos, rl.Vector2Scale(normal, margin-dist+0.1))
		dot := rl.Vector2DotProduct(b.Velocity, normal)
		if dot < 0 {
			b.Velocity = rl.Vector2Subtract(b.Velocity, rl.Vector2Scale(normal, dot))
		}
	}

	step := rl.Vector2Scale(delta, 1/float32(steps))
	for i := 0; i < steps; i++ {
		candidate := rl.Vector2Add(pos, step)
		for j := 0; j < 4; j++ {
			normal, d := nearestSurface(candidate)
			if d >= margin {
				break
			}
			candidate = rl.Vector2Add(candidate, rl.Vector2Scale(normal, margin-d+0.1))
			dot := rl.Vector2DotProduct(b.Velocity, normal)
			if dot < 0 {
				b.Velocity = rl.Vector2Subtract(b.Velocity, rl.Vector2Scale(normal, dot))
			}
			into := rl.Vector2DotProduct(step, normal)
			if into < 0 {
				step = rl.Vector2Subtract(step, rl.Vector2Scale(normal, into))
			}
		}
		pos = candidate
	}
	b.Position = pos
}
