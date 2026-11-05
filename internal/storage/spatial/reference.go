// Package spatial names the coordinate reference systems used by saved geometry.
package spatial

const (
	// SRIDWGS84 stores GPS longitude and latitude in degrees (EPSG:4326).
	SRIDWGS84 = 4326
	// SRIDWebMercator stores projected meters for web map tiles (EPSG:3857).
	SRIDWebMercator = 3857
)
