package proj

import "encoding/json"

// Projection represents a specific coordinate reference system.
type Projection struct {
	Code    string
	Name    string
	Proj4   string
	OGCWKT  string
	ESRIWKT string

	// conv is the cached conversion object for this projection.
	conv *conversion
}

// NewProjection creates a new Projection object
func NewProjection(code, name, proj4Str, ogcWKT, esriWKT string) (*Projection, error) {
	conv, err := newConversion(proj4Str)
	if err != nil {
		return nil, err
	}
	return &Projection{
		Code:    code,
		Name:    name,
		Proj4:   proj4Str,
		OGCWKT:  ogcWKT,
		ESRIWKT: esriWKT,
		conv:    conv,
	}, nil
}

// NewProjectionFromEPSG creates a new Projection object by retrieving projection
// info for a given EPSG code from epsg.io.
func NewProjectionFromEPSG(epsg string) (*Projection, error) {
	proj4Str, err := getFromEPSGAPI(epsg, "proj4")
	if err != nil {
		return nil, err
	}

	ogcWKT, err := getFromEPSGAPI(epsg, "prettywkt")
	if err != nil {
		return nil, err
	}
	esriWKT, err := getFromEPSGAPI(epsg, "esriwkt")
	if err != nil {
		return nil, err
	}
	jsonStr, err := getFromEPSGAPI(epsg, "json")
	if err != nil {
		return nil, err
	}

	// Parse the JSON string into a map
	var jsonData map[string]any
	err = json.Unmarshal([]byte(jsonStr), &jsonData)
	if err != nil {
		return nil, err
	}

	conv, err := newConversion(proj4Str)
	if err != nil {
		return nil, err
	}

	// Extract name from JSON data
	name := ""
	if jsonData != nil {
		if nameValue, ok := jsonData["name"]; ok {
			if nameStr, ok := nameValue.(string); ok {
				name = nameStr
			}
		}
	}

	return &Projection{
		Code:    epsg,
		Name:    name,
		Proj4:   proj4Str,
		OGCWKT:  ogcWKT,
		ESRIWKT: esriWKT,
		conv:    conv,
	}, nil
}

// Convert performs a forward conversion from WGS84 (lon/lat degrees)
// to the projected system of the Projection object.
func (p *Projection) Convert(input []float64) ([]float64, error) {
	return p.conv.convert(input)
}

// Inverse performs an inverse conversion from the projected system
// of the Projection object to WGS84 (lon/lat degrees).
func (p *Projection) Inverse(input []float64) ([]float64, error) {
	return p.conv.inverse(input)
}

func WGS84CRS() *Projection {
	return &Projection{
		Code:  "4326",
		Name:  "WGS 84",
		Proj4: "+proj=longlat +ellps=WGS84 +datum=WGS84 +no_defs",
		OGCWKT: `GEOGCS["WGS 84",
  DATUM["WGS_1984",
    SPHEROID["WGS 84",6378137,298.257223563,AUTHORITY["EPSG","7030"]],
    AUTHORITY["EPSG","6326"]],
  PRIMEM["Greenwich",0,AUTHORITY["EPSG","8901"]],
  UNIT["degree",0.0174532925199433,AUTHORITY["EPSG","9122"]],
  AUTHORITY["EPSG","4326"]]`,
		ESRIWKT: `GEOGCS["GCS_WGS_1984",
  DATUM["D_WGS_1984",
    SPHEROID["WGS_1984",6378137.0,298.257223563]],
  PRIMEM["Greenwich",0.0],
  UNIT["Degree",0.0174532925199433]]`,
	}
}
