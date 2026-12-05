// Package env : l'environnement de la simulation. On y trouve la grille
// (profondeur, densités), les objets passifs (ports, zones), l'état physique
// des agents (position, vitesse...) et le calcul des collisions.
//
// Les coordonnées sont en mètres en UTM 28N, et les vitesses en m/s.
package env

import "math"

// Vec2 est un point ou un vecteur du plan (m).
type Vec2 struct{ X, Y float64 }

func (a Vec2) Add(b Vec2) Vec2             { return Vec2{a.X + b.X, a.Y + b.Y} }
func (a Vec2) Sub(b Vec2) Vec2             { return Vec2{a.X - b.X, a.Y - b.Y} }
func (a Vec2) Scale(k float64) Vec2        { return Vec2{a.X * k, a.Y * k} }
func (a Vec2) Norm() float64               { return math.Hypot(a.X, a.Y) }
func (a Vec2) Dist(b Vec2) float64         { return a.Sub(b).Norm() }
func (a Vec2) Angle() float64              { return math.Atan2(a.Y, a.X) }
func FromAngle(theta float64) Vec2         { return Vec2{math.Cos(theta), math.Sin(theta)} }
func (a Vec2) Lerp(b Vec2, t float64) Vec2 { return a.Add(b.Sub(a).Scale(t)) }
