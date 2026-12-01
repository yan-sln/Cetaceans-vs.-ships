package env

import "math"

// Projection UTM (WGS84, hémisphère nord) avec les formules de Snyder.
// On a moins de 1 m d'erreur sur tout l'archipel, même à El Hierro qui est à
// 3° du méridien central. Toute la simulation est en UTM 28N (EPSG:32628),
// comme la grille de bathymétrie.

const (
	wgs84A  = 6378137.0
	wgs84F  = 1 / 298.257223563
	utmK0   = 0.9996
	utmE0   = 500000.0
	ZoneUTM = 28 // Canaries
)

// LonLatToUTM convertit des degrés WGS84 (lon, lat) en mètres UTM (hémisphère nord).
func LonLatToUTM(lon, lat float64, zone int) Vec2 {
	e2 := wgs84F * (2 - wgs84F)
	ep2 := e2 / (1 - e2)
	phi := lat * math.Pi / 180
	lam := lon * math.Pi / 180
	lam0 := float64(zone*6-183) * math.Pi / 180

	sin, cos, tan := math.Sin(phi), math.Cos(phi), math.Tan(phi)
	N := wgs84A / math.Sqrt(1-e2*sin*sin)
	T := tan * tan
	C := ep2 * cos * cos
	A := cos * (lam - lam0)
	e4, e6 := e2*e2, e2*e2*e2
	M := wgs84A * ((1-e2/4-3*e4/64-5*e6/256)*phi -
		(3*e2/8+3*e4/32+45*e6/1024)*math.Sin(2*phi) +
		(15*e4/256+45*e6/1024)*math.Sin(4*phi) -
		(35*e6/3072)*math.Sin(6*phi))

	x := utmK0*N*(A+(1-T+C)*math.Pow(A, 3)/6+
		(5-18*T+T*T+72*C-58*ep2)*math.Pow(A, 5)/120) + utmE0
	y := utmK0 * (M + N*tan*(A*A/2+(5-T+9*C+4*C*C)*math.Pow(A, 4)/24+
		(61-58*T+T*T+600*C-330*ep2)*math.Pow(A, 6)/720))
	return Vec2{x, y}
}

// LonLat convertit des degrés WGS84 en position de simulation (UTM 28N).
func LonLat(lon, lat float64) Vec2 { return LonLatToUTM(lon, lat, ZoneUTM) }

// UTMToLonLat fait l'inverse : mètres UTM (hémisphère nord) vers degrés WGS84
// (lon, lat), avec les formules de Snyder. Largement moins d'un mètre
// d'erreur sur l'archipel.
func UTMToLonLat(p Vec2, zone int) (lon, lat float64) {
	e2 := wgs84F * (2 - wgs84F)
	ep2 := e2 / (1 - e2)
	e4, e6 := e2*e2, e2*e2*e2
	x := p.X - utmE0
	M := p.Y / utmK0
	mu := M / (wgs84A * (1 - e2/4 - 3*e4/64 - 5*e6/256))
	e1 := (1 - math.Sqrt(1-e2)) / (1 + math.Sqrt(1-e2))
	phi1 := mu + (3*e1/2-27*math.Pow(e1, 3)/32)*math.Sin(2*mu) +
		(21*e1*e1/16-55*math.Pow(e1, 4)/32)*math.Sin(4*mu) +
		(151*math.Pow(e1, 3)/96)*math.Sin(6*mu) +
		(1097*math.Pow(e1, 4)/512)*math.Sin(8*mu)

	sin, cos, tan := math.Sin(phi1), math.Cos(phi1), math.Tan(phi1)
	C1 := ep2 * cos * cos
	T1 := tan * tan
	N1 := wgs84A / math.Sqrt(1-e2*sin*sin)
	R1 := wgs84A * (1 - e2) / math.Pow(1-e2*sin*sin, 1.5)
	D := x / (N1 * utmK0)

	phi := phi1 - (N1*tan/R1)*(D*D/2-
		(5+3*T1+10*C1-4*C1*C1-9*ep2)*math.Pow(D, 4)/24+
		(61+90*T1+298*C1+45*T1*T1-252*ep2-3*C1*C1)*math.Pow(D, 6)/720)
	lam := (D - (1+2*T1+C1)*math.Pow(D, 3)/6 +
		(5-2*C1+28*T1-3*C1*C1+8*ep2+24*T1*T1)*math.Pow(D, 5)/120) / cos
	lam0 := float64(zone*6-183) * math.Pi / 180
	return (lam0 + lam) * 180 / math.Pi, phi * 180 / math.Pi
}

// ToLonLat convertit une position de simulation (UTM 28N) en degrés WGS84.
func ToLonLat(p Vec2) (lon, lat float64) { return UTMToLonLat(p, ZoneUTM) }
