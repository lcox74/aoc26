package tools

// Vec is a 2D integer point or step on a grid.
type Vec struct{ X, Y int }

func (a Vec) Add(b Vec) Vec   { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec   { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Scale(k int) Vec { return Vec{a.X * k, a.Y * k} }
func (a Vec) Div(k int) Vec   { return Vec{a.X / k, a.Y / k} }
func (a Vec) Cross(b Vec) int { return a.X*b.Y - a.Y*b.X }
func (a Vec) Dot(b Vec) int   { return a.X*b.X + a.Y*b.Y }

func (a Vec) Lerp(b Vec, t float32) Vec {
	return Vec{
		X: int((1-t)*float32(a.X) + t*float32(b.X)),
		Y: int((1-t)*float32(a.Y) + t*float32(b.Y)),
	}
}
