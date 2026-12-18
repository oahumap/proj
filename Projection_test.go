package proj_test

import (
	"math"
	"testing"

	"github.com/oahumap/proj"
)

func TestNewProjectionAndConvert(t *testing.T) {
	const tol = 1.0e-2

	for _, tc := range testcases {
		p, err := proj.NewProjection("", "test", tc.proj4, "", "")
		if err != nil {
			t.Fatalf("proj %s: unexpected error creating projection: %v", tc.proj4, err)
		}
		if p == nil {
			t.Fatalf("proj %s: expected non-nil projection", tc.proj4)
		}

		outputA, err := p.Convert(inputA)
		if err != nil {
			t.Fatalf("proj %s: unexpected error converting inputA: %v", tc.proj4, err)
		}

		outputB, err := p.Convert(inputB)
		if err != nil {
			t.Fatalf("proj %s: unexpected error converting inputB: %v", tc.proj4, err)
		}

		invA, err := p.Inverse(tc.expectedA)
		if err != nil {
			t.Fatalf("proj %s: unexpected error inverting expectedA: %v", tc.proj4, err)
		}

		invB, err := p.Inverse(tc.expectedB)
		if err != nil {
			t.Fatalf("proj %s: unexpected error inverting expectedB: %v", tc.proj4, err)
		}

		for i := range tc.expectedA {
			if math.Abs(tc.expectedA[i]-outputA[i]) > tol {
				t.Errorf("proj:%s, input=A.%d: expected %f, got %f", tc.proj4, i, tc.expectedA[i], outputA[i])
			}
		}
		for i := range tc.expectedB {
			if math.Abs(tc.expectedB[i]-outputB[i]) > tol {
				t.Errorf("proj:%s, input=B.%d: expected %f, got %f", tc.proj4, i, tc.expectedB[i], outputB[i])
			}
		}

		for i := range tc.expectedA {
			if math.Abs(invA[i]-inputA[i]) > tol {
				t.Errorf("inverse: proj:%s, input=A.%d: expected %f, got %f", tc.proj4, i, inputA[i], invA[i])
			}
		}
		for i := range tc.expectedB {
			if math.Abs(invB[i]-inputB[i]) > tol {
				t.Errorf("inverse: proj:%s, input=B.%d: expected %f, got %f", tc.proj4, i, inputB[i], invB[i])
			}
		}
	}
}

func TestNewProjectionError(t *testing.T) {
	p, err := proj.NewProjection("9999", "invalid", "not a proj4 string", "", "")
	if err == nil {
		t.Fatal("expected an error for invalid proj4 string, got nil")
	}
	if p != nil {
		t.Errorf("expected nil projection on error, got %v", p)
	}
}

func TestProjectionEnsureRaisedError(t *testing.T) {
	type testcase struct {
		op          string
		pt          []float64
		expectedErr string
		proj4       string
	}

	fn := func(tc testcase) func(t *testing.T) {
		return func(t *testing.T) {
			p, err := proj.NewProjection("", "", tc.proj4, "", "")
			if err != nil {
				t.Fatalf("unexpected error creating projection: %v", err)
			}

			if tc.op == "convert" {
				_, err = p.Convert(tc.pt)
			} else {
				_, err = p.Inverse(tc.pt)
			}

			if err == nil {
				t.Errorf("didn't get expected error: %v", tc.expectedErr)
				return
			}

			if err.Error() != tc.expectedErr {
				t.Errorf("error: %v not equal to expected error: %v", err.Error(), tc.expectedErr)
			}
		}
	}

	tests := map[string]testcase{
		"3857 out of bounds WGS84": {
			op:          "convert",
			proj4:       projStrings["3857"],
			pt:          []float64{-180.0, 90.0},
			expectedErr: "tolerance condition error",
		},
		"convert bad point count": {
			op:          "convert",
			proj4:       projStrings["3395"],
			pt:          []float64{-180.0, 90.0, 11.0},
			expectedErr: "input array of lon/lat values must be an even number",
		},
		"inverse bad point count": {
			op:          "inverse",
			proj4:       projStrings["3395"],
			pt:          []float64{-180.0, 90.0, 11.0},
			expectedErr: "input array of x/y values must be an even number",
		},
	}

	for name, tc := range tests {
		t.Run(name, fn(tc))
	}
}

func TestNewProjectionFromEPSG(t *testing.T) {
	p, err := proj.NewProjectionFromEPSG("3857")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p == nil {
		t.Fatal("expected non-nil projection")
	}
	if p.Code != "3857" {
		t.Errorf("expected code 3857, got %q", p.Code)
	}
	if p.Name == "" {
		t.Error("expected non-empty Name")
	}
	if p.Proj4 == "" {
		t.Error("expected non-empty Proj4")
	}
	if p.OGCWKT == "" {
		t.Error("expected non-empty OGCWKT")
	}
	if p.ESRIWKT == "" {
		t.Error("expected non-empty ESRIWKT")
	}

	out, err := p.Convert(inputB)
	if err != nil {
		t.Fatalf("unexpected error converting inputB: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("expected 2 output values, got %d", len(out))
	}
	const tol = 1.0e-2
	if math.Abs(-8641240.37-out[0]) > tol {
		t.Errorf("expected X -8641240.37, got %f", out[0])
	}
	if math.Abs(4697899.31-out[1]) > tol {
		t.Errorf("expected Y 4697899.31, got %f", out[1])
	}
}

func TestNewProjectionFromEPSGNotFound(t *testing.T) {
	p, err := proj.NewProjectionFromEPSG("999999")
	if err == nil {
		t.Fatal("expected an error for non-existent EPSG code, got nil")
	}
	if p != nil {
		t.Errorf("expected nil projection on error, got %v", p)
	}
}
