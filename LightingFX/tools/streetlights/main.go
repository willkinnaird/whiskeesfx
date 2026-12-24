// StreetLights: builds the scenery for WhiskeesFX LightingFX UK street lights.
//
// The sim lights every road from its road data, with one look everywhere, and has no setting for street light colour
// or where they are. The only control is a scenery polygon that removes the sim's street lights inside it
// (Polygon attribute ExclusionFlags {4CACC252-E6DC-419A-B20C-16EC601DF70E}, flag 2 = street lights; MSFS 2024 SDK,
// Scenery XML properties). So:
//
//	dark  Darker countryside: the sim's street lights are removed outside towns and villages, where UK roads are
//	      mostly unlit. Towns keep the sim's lights.
//	full  As dark, and our own lamps where OpenStreetMap knows of real ones: every mapped street lamp, and main
//	      roads mapped as lit (lit=yes), a lamp every 40 m. Towns whose lamps are well mapped get our lamps in place
//	      of the sim's. Lamps are white LED or orange sodium, from the lamp's own tags where it has them, otherwise
//	      a share (-sodium) picked per road or lamp.
//
// Towns and villages come from OpenStreetMap landuse (residential, commercial, industrial, retail) and place nodes.
// The map is cut into cells of about 550 x 530 m; a cell is "town" if any of that touches it.
//
// Data: OpenStreetMap via Overpass, in 1-degree squares, saved in -cache so a second run doesn't download again.
// Positions (c) OpenStreetMap contributors, ODbL 1.0. Run once on the dev PC; the result is a normal package.
//
//	StreetLights.exe -out PackageSources\scenery -cache osm -mode full -sodium 0.25
//	StreetLights.exe ... -only 51,-1        one 1-degree square (south-west corner), to try it first
package main

import (
	"bufio"
	"crypto/md5"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	south, west, north, east = 49.0, -9.0, 61.0, 2.0 // UK and Ireland, in whole degrees
	cellLat, cellLon         = 0.005, 0.008          // ~550 m x ~530 m at 54 N
	exclusionGUID            = "{4CACC252-E6DC-419A-B20C-16EC601DF70E}"
	uniqueGUID               = "{359C73E8-06BE-4FB2-ABCB-EC942F7761D0}"
	flagStreetLights         = 2
	lampLED                  = "{a4d1c7e2-3b58-4f0a-9c61-5e2b7f1d8a01}" // WFX_StreetLamp_LED (streetlights-src)
	lampSodium               = "{a4d1c7e2-3b58-4f0a-9c61-5e2b7f1d8a02}" // WFX_StreetLamp_Sodium
	litSpacingM              = 40.0
	nearLampM                = 20.0 // a lit-road lamp this close to a mapped lamp is left out
	wellMapped               = 15   // a town cell with this many mapped lamps gets ours instead of the sim's
	overpassURL              = "https://overpass-api.de/api/interpreter"
)

var (
	nRows = int(math.Round((north - south) / cellLat))
	nCols = int(math.Round((east - west) / cellLon))
)

type element struct {
	Type   string            `json:"type"`
	ID     int64             `json:"id"`
	Lat    float64           `json:"lat"`
	Lon    float64           `json:"lon"`
	Tags   map[string]string `json:"tags"`
	Bounds *struct {
		MinLat float64 `json:"minlat"`
		MinLon float64 `json:"minlon"`
		MaxLat float64 `json:"maxlat"`
		MaxLon float64 `json:"maxlon"`
	} `json:"bounds"`
	Geometry []struct {
		Lat float64 `json:"lat"`
		Lon float64 `json:"lon"`
	} `json:"geometry"`
}

type osmData struct {
	Elements []element `json:"elements"`
	Remark   string    `json:"remark"`
}

type lamp struct {
	lat, lon float64
	sodium   bool
}

type grid struct {
	urban   []bool
	covered []bool // data for this cell came down
	lamps   []uint16
}

func (g *grid) idx(lat, lon float64) int {
	r, c := int((lat-south)/cellLat), int((lon-west)/cellLon)
	if r < 0 || r >= nRows || c < 0 || c >= nCols {
		return -1
	}
	return r*nCols + c
}

func query(s, w, n, e float64) string {
	b := fmt.Sprintf("%.4f,%.4f,%.4f,%.4f", s, w, n, e)
	return `[out:json][timeout:600];
(way[landuse~"^(residential|commercial|industrial|retail)$"](` + b + `);
 relation[landuse~"^(residential|commercial|industrial|retail)$"](` + b + `););
out bb qt;
node[place~"^(city|town|suburb|village|hamlet|neighbourhood|quarter)$"](` + b + `);
out qt;
node[highway=street_lamp](` + b + `);
out qt;
way[highway~"^(motorway|motorway_link|trunk|trunk_link|primary|primary_link|secondary|secondary_link|tertiary)$"][lit=yes](` + b + `);
out geom qt;`
}

var client = &http.Client{Timeout: 15 * time.Minute}

// fetch: one square from the cache, or Overpass (retrying, and in quarters if it's too big for one go).
func fetch(cache string, s, w, n, e float64, depth int) ([]element, error) {
	name := filepath.Join(cache, fmt.Sprintf("osm_%.3f_%.3f_%.3f_%.3f.json", s, w, n, e))
	if b, err := os.ReadFile(name); err == nil {
		var d osmData
		if json.Unmarshal(b, &d) == nil {
			return d.Elements, nil
		}
	}
	var lastErr error
	for try := 0; try < 4; try++ {
		if try > 0 {
			wait := time.Duration(30*try) * time.Second
			fmt.Printf("    waiting %v before trying again (%v)\n", wait, lastErr)
			time.Sleep(wait)
		}
		req, _ := http.NewRequest("POST", overpassURL, strings.NewReader("data="+url.QueryEscape(query(s, w, n, e))))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("User-Agent", "WhiskeesFX-LightingFX-StreetLights/0.1 (one-off build of a flight sim scenery)")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		b, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 {
			lastErr = fmt.Errorf("HTTP %d %v", resp.StatusCode, err)
			continue
		}
		var d osmData
		if err := json.Unmarshal(b, &d); err != nil {
			lastErr = err
			continue
		}
		if strings.Contains(d.Remark, "runtime error") || strings.Contains(d.Remark, "timed out") {
			lastErr = fmt.Errorf("server: %s", d.Remark)
			break // too big: split
		}
		os.WriteFile(name, b, 0o644)
		time.Sleep(2 * time.Second) // be gentle with a free service
		return d.Elements, nil
	}
	if depth >= 3 {
		return nil, lastErr
	}
	fmt.Printf("    splitting %.2f,%.2f into quarters\n", s, w)
	mlat, mlon := (s+n)/2, (w+e)/2
	var all []element
	for _, q := range [][4]float64{{s, w, mlat, mlon}, {s, mlon, mlat, e}, {mlat, w, n, mlon}, {mlat, mlon, n, e}} {
		els, err := fetch(cache, q[0], q[1], q[2], q[3], depth+1)
		if err != nil {
			return nil, err
		}
		all = append(all, els...)
	}
	return all, nil
}

func distM(lat1, lon1, lat2, lon2 float64) float64 {
	n, e := (lat2-lat1)*111195, (lon2-lon1)*111195*math.Cos(lat1*math.Pi/180)
	return math.Hypot(n, e)
}

func hash01(s string) float64 {
	h := md5.Sum([]byte(s))
	return float64(uint32(h[0])<<24|uint32(h[1])<<16|uint32(h[2])<<8|uint32(h[3])) / 4294967296.0
}

func guidOf(s string) string {
	h := md5.Sum([]byte(s))
	return fmt.Sprintf("{%X-%X-%X-%X-%X}", h[0:4], h[4:6], h[6:8], h[8:10], h[10:16])
}

// sodiumFromTags: true/false when the lamp says what it is, nil when it doesn't.
func sodiumFromTags(t map[string]string) *bool {
	yes, no := true, false
	for _, k := range []string{"lamp_type", "light:method", "light:colour", "light:color", "lamp:type"} {
		v := strings.ToLower(t[k])
		switch {
		case v == "":
		case strings.Contains(v, "sodium"), strings.Contains(v, "orange"), strings.Contains(v, "yellow"):
			return &yes
		case strings.Contains(v, "led"), strings.Contains(v, "white"), strings.Contains(v, "metal_halide"), strings.Contains(v, "mercury"):
			return &no
		}
	}
	return nil
}

var placeRadius = map[string]float64{"city": 2500, "town": 1200, "suburb": 600, "quarter": 500, "village": 400, "neighbourhood": 300, "hamlet": 150}

func main() {
	out := flag.String("out", `PackageSources\scenery`, "folder for the scenery XML")
	cache := flag.String("cache", "osm", "folder for downloaded map data")
	mode := flag.String("mode", "full", "dark (darker countryside) or full (and our own lamps)")
	sodium := flag.Float64("sodium", 0.25, "share of lamps that are orange sodium where the map doesn't say: 0.25 or 25 (%)")
	only := flag.String("only", "", "lat,lon: just the 1-degree square with this south-west corner")
	flag.Parse()
	if *sodium > 1 { // given as a percentage
		*sodium /= 100
	}
	if *mode != "dark" && *mode != "full" {
		fail("-mode must be dark or full")
	}
	os.MkdirAll(*cache, 0o755)
	os.MkdirAll(*out, 0o755)
	g := &grid{urban: make([]bool, nRows*nCols), covered: make([]bool, nRows*nCols), lamps: make([]uint16, nRows*nCols)}
	var tiles [][2]int
	for la := int(south); la < int(north); la++ {
		for lo := int(west); lo < int(east); lo++ {
			tiles = append(tiles, [2]int{la, lo})
		}
	}
	if *only != "" {
		p := strings.Split(*only, ",")
		la, err1 := strconv.Atoi(strings.TrimSpace(p[0]))
		lo, err2 := strconv.Atoi(strings.TrimSpace(p[len(p)-1]))
		if len(p) != 2 || err1 != nil || err2 != nil {
			fail("-only wants lat,lon in whole degrees, e.g. 51,-1")
		}
		tiles = [][2]int{{la, lo}}
	}
	var mapped []lamp
	type road struct {
		id  int64
		pts [][2]float64
	}
	var roads []road
	failed := 0
	for i, t := range tiles {
		s, w := float64(t[0]), float64(t[1])
		fmt.Printf("[%d/%d] map data %d,%d\n", i+1, len(tiles), t[0], t[1])
		els, err := fetch(*cache, s, w, s+1, w+1, 0)
		if err != nil {
			fmt.Printf("    COULDN'T GET this square (%v): left as it is. Run again later to fill it in.\n", err)
			failed++
			continue
		}
		for r := int((s - south) / cellLat); r < int((s+1-south)/cellLat); r++ {
			for c := int((w - west) / cellLon); c < int((w+1-west)/cellLon) && c < nCols; c++ {
				if r >= 0 && r < nRows && c >= 0 {
					g.covered[r*nCols+c] = true
				}
			}
		}
		for _, e := range els {
			switch {
			case e.Bounds != nil && e.Tags["landuse"] != "":
				b := e.Bounds
				if b.MaxLat-b.MinLat > 0.1 || b.MaxLon-b.MinLon > 0.15 {
					continue // a huge area: a mapping oddity, not a town
				}
				for la := b.MinLat; la <= b.MaxLat+cellLat; la += cellLat {
					for lo := b.MinLon; lo <= b.MaxLon+cellLon; lo += cellLon {
						if k := g.idx(math.Min(la, b.MaxLat), math.Min(lo, b.MaxLon)); k >= 0 {
							g.urban[k] = true
						}
					}
				}
			case e.Type == "node" && e.Tags["place"] != "":
				rad := placeRadius[e.Tags["place"]]
				dl, dn := rad/111195, rad/(111195*math.Cos(e.Lat*math.Pi/180))
				for la := e.Lat - dl; la <= e.Lat+dl+cellLat; la += cellLat / 2 {
					for lo := e.Lon - dn; lo <= e.Lon+dn+cellLon; lo += cellLon / 2 {
						cl, cn := math.Min(la, e.Lat+dl), math.Min(lo, e.Lon+dn)
						if distM(e.Lat, e.Lon, cl, cn) <= rad+300 {
							if k := g.idx(cl, cn); k >= 0 {
								g.urban[k] = true
							}
						}
					}
				}
			case e.Type == "node" && e.Tags["highway"] == "street_lamp":
				sod := hash01(fmt.Sprintf("n%d", e.ID)) < *sodium
				if v := sodiumFromTags(e.Tags); v != nil {
					sod = *v
				}
				mapped = append(mapped, lamp{e.Lat, e.Lon, sod})
				if k := g.idx(e.Lat, e.Lon); k >= 0 && g.lamps[k] < 65535 {
					g.lamps[k]++
				}
			case e.Type == "way" && len(e.Geometry) > 1:
				pts := make([][2]float64, len(e.Geometry))
				for j, p := range e.Geometry {
					pts[j] = [2]float64{p.Lat, p.Lon}
				}
				roads = append(roads, road{e.ID, pts})
			}
		}
	}
	excluded := func(k int) bool {
		if k < 0 || !g.covered[k] {
			return false
		}
		if !g.urban[k] {
			return true
		}
		return *mode == "full" && g.lamps[k] >= wellMapped
	}

	// our lamps (full): mapped lamps, then lit main roads, only where the sim's lights are removed
	var lamps []lamp
	if *mode == "full" {
		near := map[[2]int][]lamp{}
		key := func(lat, lon float64) [2]int {
			return [2]int{int(math.Floor(lat / 0.0003)), int(math.Floor(lon / 0.0005))}
		}
		for _, l := range mapped {
			if excluded(g.idx(l.lat, l.lon)) {
				lamps = append(lamps, l)
				near[key(l.lat, l.lon)] = append(near[key(l.lat, l.lon)], l)
			}
		}
		closeToMapped := func(lat, lon float64) bool {
			k := key(lat, lon)
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					for _, l := range near[[2]int{k[0] + dy, k[1] + dx}] {
						if distM(lat, lon, l.lat, l.lon) < nearLampM {
							return true
						}
					}
				}
			}
			return false
		}
		seen := map[int64]bool{}
		for _, r := range roads {
			if seen[r.id] {
				continue // a way in two squares comes down twice
			}
			seen[r.id] = true
			sod := hash01(fmt.Sprintf("w%d", r.id)) < *sodium // one road, one kind of lamp
			carry := litSpacingM / 2
			for j := 1; j < len(r.pts); j++ {
				a, b := r.pts[j-1], r.pts[j]
				seg := distM(a[0], a[1], b[0], b[1])
				for d := carry; d < seg; d += litSpacingM {
					f := d / seg
					lat, lon := a[0]+(b[0]-a[0])*f, a[1]+(b[1]-a[1])*f
					if excluded(g.idx(lat, lon)) && !closeToMapped(lat, lon) {
						lamps = append(lamps, lamp{lat, lon, sod})
					}
				}
				carry = math.Mod(carry-seg, litSpacingM)
				if carry < 0 {
					carry += litSpacingM
				}
			}
		}
	}

	// write: per 1-degree square, exclusion rectangles (runs of cells along a row, joined with the rows above when
	// they line up) and our lamps
	old, _ := filepath.Glob(filepath.Join(*out, "WFX_Streets_*.xml"))
	for _, f := range old {
		os.Remove(f)
	}
	byTile := map[[2]int][]lamp{}
	for _, l := range lamps {
		k := [2]int{int(math.Floor(l.lat)), int(math.Floor(l.lon))}
		byTile[k] = append(byTile[k], l)
	}
	totalPolys, totalCells, totalLamps, sodiumLamps := 0, 0, 0, 0
	for _, t := range tiles {
		r0, r1 := int((float64(t[0])-south)/cellLat+0.5), int((float64(t[0]+1)-south)/cellLat+0.5)
		c0, c1 := int((float64(t[1])-west)/cellLon+0.5), int((float64(t[1]+1)-west)/cellLon+0.5)
		if c1 > nCols {
			c1 = nCols
		}
		type rect struct{ r0, r1, c0, c1 int } // rows r0..r1-1, cols c0..c1-1
		open := map[[2]int]*rect{}             // by column span, still growing upwards
		var rects []rect
		for r := r0; r < r1; r++ {
			next := map[[2]int]*rect{}
			for c := c0; c < c1; {
				if !excluded(r*nCols + c) {
					c++
					continue
				}
				s := c
				for c < c1 && excluded(r*nCols+c) {
					c++
				}
				totalCells += c - s
				span := [2]int{s, c}
				if o := open[span]; o != nil {
					o.r1 = r + 1
					next[span] = o
					delete(open, span)
				} else {
					next[span] = &rect{r, r + 1, s, c}
				}
			}
			for _, o := range open {
				rects = append(rects, *o)
			}
			open = next
		}
		for _, o := range open {
			rects = append(rects, *o)
		}
		tl := byTile[t]
		if len(rects) == 0 && len(tl) == 0 {
			continue
		}
		sort.Slice(rects, func(i, j int) bool {
			if rects[i].r0 != rects[j].r0 {
				return rects[i].r0 < rects[j].r0
			}
			return rects[i].c0 < rects[j].c0
		})
		sort.Slice(tl, func(i, j int) bool {
			if tl[i].lat != tl[j].lat {
				return tl[i].lat < tl[j].lat
			}
			return tl[i].lon < tl[j].lon
		})
		// the sim compiles big files slowly: polygons in one file, lamps in files of up to 100,000
		name := fmt.Sprintf("WFX_Streets_%s%02d_%s%03d", map[bool]string{true: "N", false: "S"}[t[0] >= 0], abs(t[0]), map[bool]string{true: "E", false: "W"}[t[1] >= 0], abs(t[1]))
		if len(rects) > 0 {
			w := newXML(filepath.Join(*out, name+"_dark.xml"))
			for _, rc := range rects {
				s, n := south+float64(rc.r0)*cellLat, south+float64(rc.r1)*cellLat
				we, ea := west+float64(rc.c0)*cellLon, west+float64(rc.c1)*cellLon
				fmt.Fprintf(w, "\t<Polygon version=\"0.4.0\" altitude=\"0.0\">\r\n"+
					"\t\t<Attribute name=\"UniqueGUID\" guid=\"%s\" type=\"GUID\" value=\"%s\"/>\r\n"+
					"\t\t<Attribute name=\"ExclusionFlags\" guid=\"%s\" type=\"UINT32\" value=\"%d\"/>\r\n"+
					"\t\t<Vertex lat=\"%.6f\" lon=\"%.6f\"/>\r\n\t\t<Vertex lat=\"%.6f\" lon=\"%.6f\"/>\r\n"+
					"\t\t<Vertex lat=\"%.6f\" lon=\"%.6f\"/>\r\n\t\t<Vertex lat=\"%.6f\" lon=\"%.6f\"/>\r\n\t</Polygon>\r\n",
					uniqueGUID, guidOf(fmt.Sprintf("wfx-streets-%d-%d-%d-%d", rc.r0, rc.r1, rc.c0, rc.c1)), exclusionGUID, flagStreetLights,
					s, we, n, we, n, ea, s, ea)
			}
			closeXML(w)
			totalPolys += len(rects)
		}
		for part := 0; part*100000 < len(tl); part++ {
			w := newXML(filepath.Join(*out, fmt.Sprintf("%s_lamps%d.xml", name, part+1)))
			for _, l := range tl[part*100000 : min(len(tl), (part+1)*100000)] {
				gd := lampLED
				if l.sodium {
					gd = lampSodium
					sodiumLamps++
				}
				fmt.Fprintf(w, "\t<SceneryObject lat=\"%.7f\" lon=\"%.7f\" alt=\"0.0\" pitch=\"0\" bank=\"0\" heading=\"0\" "+
					"altitudeIsAgl=\"TRUE\" imageComplexity=\"VERY_SPARSE\" snapToGround=\"TRUE\" snapToNormal=\"FALSE\">"+
					"<LibraryObject name=\"%s\" scale=\"1.0\"/></SceneryObject>\r\n", l.lat, l.lon, gd)
			}
			closeXML(w)
			totalLamps += len(tl[part*100000 : min(len(tl), (part+1)*100000)])
		}
	}
	km2 := float64(totalCells) * cellLat * 111.195 * cellLon * 111.195 * math.Cos(54*math.Pi/180)
	sum := fmt.Sprintf("Mode %s. Street lights removed over about %.0f km2 (%d polygons). Our lamps: %d (%d sodium, %d LED); "+
		"mapped lamps in the data %d, lit main roads %d.", *mode, km2, totalPolys, totalLamps, sodiumLamps, totalLamps-sodiumLamps, len(mapped), len(roads))
	sum += busiest(lamps)
	if failed > 0 {
		sum += fmt.Sprintf(" %d squares couldn't be downloaded: run again to fill them in.", failed)
	}
	fmt.Println("\n" + sum)
	os.WriteFile(filepath.Join(*out, "..", "..", "streetlights-summary.txt"), []byte(sum+"\r\n"), 0o644)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func newXML(path string) *bufio.Writer {
	f, err := os.Create(path)
	if err != nil {
		fail(err.Error())
	}
	w := bufio.NewWriterSize(f, 1<<20)
	files[w] = f
	w.WriteString("<?xml version=\"1.0\" encoding=\"utf-8\"?>\r\n" +
		"<!-- WhiskeesFX LightingFX street lights. Map data (c) OpenStreetMap contributors, ODbL 1.0. -->\r\n" +
		"<FSData version=\"9.0\">\r\n")
	return w
}

var files = map[*bufio.Writer]*os.File{}

func closeXML(w *bufio.Writer) {
	w.WriteString("</FSData>\r\n")
	w.Flush()
	files[w].Close()
	delete(files, w)
}

func fail(msg string) {
	fmt.Println("ERROR:", msg)
	os.Exit(1)
}

// busiest: for frame rate, how many of our lamps can be around the user at once. Each lamp is one scenery object
// and one real light. Counted over squares of about 4 x 4 km and 10 x 10 km centred on each cell (the cells near
// the aircraft are the ones the sim draws in detail), reporting the worst place.
func busiest(lamps []lamp) string {
	if len(lamps) == 0 {
		return ""
	}
	cnt := make([]uint32, nRows*nCols)
	for _, l := range lamps {
		if k := (&grid{}).idx(l.lat, l.lon); k >= 0 {
			cnt[k]++
		}
	}
	// prefix sums: pre[(r+1)*(nCols+1)+c+1] = lamps in rows < r+1, cols < c+1
	W := nCols + 1
	pre := make([]uint32, (nRows+1)*W)
	for r := 0; r < nRows; r++ {
		var row uint32
		for c := 0; c < nCols; c++ {
			row += cnt[r*nCols+c]
			pre[(r+1)*W+c+1] = pre[r*W+c+1] + row
		}
	}
	box := func(r, c, hr, hc int) uint32 {
		r0, r1, c0, c1 := max(0, r-hr), min(nRows, r+hr+1), max(0, c-hc), min(nCols, c+hc+1)
		return pre[r1*W+c1] - pre[r0*W+c1] - pre[r1*W+c0] + pre[r0*W+c0]
	}
	worst := func(hr, hc int) (uint32, float64, float64) {
		var best uint32
		var bl, bo float64
		for k, n := range cnt {
			if n == 0 {
				continue
			}
			r, c := k/nCols, k%nCols
			if v := box(r, c, hr, hc); v > best {
				best, bl, bo = v, south+(float64(r)+0.5)*cellLat, west+(float64(c)+0.5)*cellLon
			}
		}
		return best, bl, bo
	}
	n4, la4, lo4 := worst(3, 4)     // ~3.9 x 4.7 km
	n10, la10, lo10 := worst(9, 10) // ~10.6 x 11 km
	return fmt.Sprintf(" Busiest places (each lamp is one object and one real light): %d lamps within about 4 x 4 km "+
		"(near %.3f, %.3f); %d within about 10 x 10 km (near %.3f, %.3f).", n4, la4, lo4, n10, la10, lo10)
}
