package geography

import (
	"fmt"
)

// This setup isn't conducive to geometries beyond points
type Location interface {
	Area() float64
	Centroid() Location
	Count() int
	Location(idx int) Location
	Point(idx int) (float64, float64, float64)
	SRID() string
	X(idx int) float64
	Y(idx int) float64
	Z(idx int) float64
}

type Point struct {
	x    []float64
	y    []float64
	z    []float64
	srid string
}

func (p *Point) AddPoint(x float64, y float64, z float64) {
	p.x = append(p.x, x)
	p.y = append(p.y, y)
	p.z = append(p.z, z)
}
func (p Point) Area() float64 {
	return 0.0
}
func (p Point) Centroid() Location {
	// for now we are assuming all Point instances are single points,
	// however the interface allows for MultiPoint Locations making the
	// correct implementation of this function more challenging
	return p.Location(0)
}
func (p Point) Count() int {
	return len(p.x)
}
func (p Point) Location(idx int) Location {
	pout := Point{x: []float64{p.x[idx]}, y: []float64{p.y[idx]}, z: []float64{p.z[idx]}}
	return pout
}
func (p Point) Point(idx int) (float64, float64, float64) {
	return p.x[idx], p.y[idx], p.z[idx]
}
func (p *Point) SetPoint(idx int, x float64, y float64, z float64) {
	p.x[idx] = x
	p.y[idx] = y
	p.y[idx] = z
}
func (p *Point) SetSRID(srid string) {
	p.srid = srid
}
func (p Point) SRID() string {
	return p.srid
}
func (p Point) X(idx int) float64 {
	return p.x[idx]
}
func (p Point) Y(idx int) float64 {
	return p.y[idx]
}
func (p Point) Z(idx int) float64 {
	return p.z[idx]
}

type BBox struct {
	Bbox []float64
}

type GeoJsonGeometry struct {
	Type        string    `json:"type"`
	Coordinates []float64 `json:"coordinates"`
}
type Projected interface {
	SpatialReference() string
	UpdateSpatialReference(sr_wkt string)
}

func (bb BBox) ToString() string {
	return fmt.Sprintf("%f,%f,%f,%f,%f,%f,%f,%f,%f,%f",
		bb.Bbox[0], bb.Bbox[1],
		bb.Bbox[2], bb.Bbox[1],
		bb.Bbox[2], bb.Bbox[3],
		bb.Bbox[0], bb.Bbox[3],
		bb.Bbox[0], bb.Bbox[1])
}
func (bb BBox) Contains(p Location) bool {
	//TODO: will need to update function or add new functions to support specific Location implementation (currently assuming Point)
	return bb.Bbox[0] <= p.X(0) && p.X(0) <= bb.Bbox[2] && bb.Bbox[1] <= p.Y(0) && p.Y(0) <= bb.Bbox[3]
}
func (gjg GeoJsonGeometry) ToPointLocation() Point {
	p := Point{}
	p.AddPoint(gjg.Coordinates[0], gjg.Coordinates[1], 0)
	return p
}
