package geography

import (
	"fmt"
)

type Location interface {
	X() float64
	Y() float64
	Z() float64
	SRID() string
}

type Point struct {
	x    float64
	y    float64
	z    float64
	srid string
}

func (p Point) X() float64 {
	return p.x
}
func (p Point) Y() float64 {
	return p.y
}
func (p Point) Z() float64 {
	return p.z
}
func (p Point) SRID() string {
	return p.srid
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
	return bb.Bbox[0] <= p.X() && p.X() <= bb.Bbox[2] && bb.Bbox[1] <= p.Y() && p.Y() <= bb.Bbox[3]
}
func (gjg GeoJsonGeometry) ToLocation() Location {
	return Point{
		x:    gjg.Coordinates[0],
		z:    gjg.Coordinates[1],
		srid: "",
	}
}
