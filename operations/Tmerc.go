// Copyright (C) 2018, Michael P. Gerlek (Flaxen Consulting)
//
// Portions of this code were derived from the PROJ.4 software
// In keeping with the terms of the PROJ.4 project, this software
// is provided under the MIT-style license in `LICENSE.md` and may
// additionally be subject to the copyrights of the PROJ.4 authors.

/*
 *                   Transverse Mercator implementations
 *
 * In this file two transverse mercator implementations are found. One of Gerald
 * Evenden/John Snyder origin and one of Knud Poder/Karsten Engsager origin. The
 * former is regarded as "approximate" in the following and the latter is
 * "exact". This word choice has been made to distinguish between the two
 * algorithms, where the Evenden/Snyder implementation is the faster, less
 * accurate implementation and the Poder/Engsager algorithm is a slightly
 * slower, but more accurate implementation.
 */

package operations

import (
	"errors"
	"math"

	"github.com/oahumap/proj/core"
	"github.com/oahumap/proj/support"
)

func init() {
	core.RegisterConvertLPToXY("tmerc",
		"Transverse Mercator",
		"\n\tCyl, Sph&Ell\n\tlat_0=(0) lon_0=(0)",
		NewTmerc,
	)
}

// Tmerc implements core.IOperation and core.ConvertLPToXY
type Tmerc struct {
	core.Operation

	// Evenden/Snyder approximation data
	esp float64
	ml0 float64
	en  []float64

	// Poder/Engsager exact method data
	Qn  float64    // Meridional quadrant, scaled to the projection
	Zb  float64    // Radius vector in polar coordinate systems
	cgb [6]float64 // Constants for Gauss -> Geographic latitude
	cbg [6]float64 // Constants for Geographic latitude -> Gauss
	utg [6]float64 // Constants for transverse mercator -> geographic
	gtu [6]float64 // Constants for geographic -> transverse mercator

	useExact bool // Whether to use exact or approximate method
}

// Constants for approximate transverse mercator
const (
	EPS10 = 1e-10
	FC1   = 1.0
	FC2   = 0.5
	FC3   = 0.16666666666666666666
	FC4   = 0.08333333333333333333
	FC5   = 0.05
	FC6   = 0.03333333333333333333
	FC7   = 0.02380952380952380952
	FC8   = 0.01785714285714285714

	// Constant for exact transverse mercator
	ProjEtmercOrder = 6
)

// NewTmerc returns a new Tmerc
func NewTmerc(system *core.System, desc *core.OperationDescription) (core.IConvertLPToXY, error) {
	op := &Tmerc{}
	op.System = system

	err := op.setup(system)
	if err != nil {
		return nil, err
	}

	return op, nil
}

func (op *Tmerc) setup(sys *core.System) error {
	// Determine which algorithm to use.
	// Exact for ellipsoidal, approximate for spherical
	op.useExact = sys.Ellipsoid.Es > 0

	if !op.useExact {
		// Spherical/approximate case
		return op.setupApprox(sys)
	} else {
		// Ellipsoidal case
		if err := op.setupApprox(sys); err != nil {
			return err
		}
		return op.setupExact(sys)
	}
}

func (op *Tmerc) setupApprox(sys *core.System) error {
	if sys.Ellipsoid.Es != 0 {
		op.en = support.Enfn(sys.Ellipsoid.Es)
		if len(op.en) == 0 {
			return errors.New("failed to initialize meridian distance")
		}
		op.ml0 = support.Mlfn(sys.Phi0, math.Sin(sys.Phi0), math.Cos(sys.Phi0), op.en)
		op.esp = sys.Ellipsoid.Es / (1 - sys.Ellipsoid.Es)
	} else {
		// For spherical case
		op.esp = 1.0
		op.ml0 = 0.5 * op.esp
	}
	return nil
}

func (op *Tmerc) setupExact(sys *core.System) error {
	n := sys.Ellipsoid.N
	op.Qn = sys.K0 / (1 + n) * (1 + n*n/4 + n*n*n*n/64 + n*n*n*n*n*n/256)
	op.Zb = 0

	n2 := n * n
	n3 := n2 * n
	n4 := n2 * n2
	n5 := n4 * n
	n6 := n4 * n2

	op.cgb[0] = n * (2 + n*(-2.0/3.0+n*(-2+n*(116.0/45.0+n*(26.0/45.0+n*(-2854.0/675.0))))))
	op.cgb[1] = n2 * (7.0/3.0 + n*(-8.0/5.0+n*(-227.0/45.0+n*(2704.0/315.0+n*(2323.0/945.0)))))
	op.cgb[2] = n3 * (56.0/15.0 + n*(-136.0/35.0+n*(-1262.0/105.0+n*(73814.0/2835.0))))
	op.cgb[3] = n4 * (4279.0/630.0 + n*(-332.0/35.0+n*(-399572.0/14175.0)))
	op.cgb[4] = n5 * (4174.0/315.0 + n*(-144838.0/6237.0))
	op.cgb[5] = n6 * (601676.0 / 22275.0)

	op.cbg[0] = n * (-2 + n*(2.0/3.0+n*(4.0/3.0+n*(-82.0/45.0+n*(32.0/45.0+n*(4642.0/4725.0))))))
	op.cbg[1] = n2 * (5.0/3.0 + n*(-16.0/15.0+n*(-13.0/9.0+n*(904.0/315.0+n*(-1522.0/945.0)))))
	op.cbg[2] = n3 * (-26.0/15.0 + n*(34.0/21.0+n*(8.0/5.0+n*(-12686.0/2835.0))))
	op.cbg[3] = n4 * (-1237.0/630.0 + n*(12.0/5.0+n*(-24832.0/14175.0)))
	op.cbg[4] = n5 * (-734.0/315.0 + n*(109598.0/31185.0))
	op.cbg[5] = n6 * (-444337.0 / 155925.0)

	op.utg[0] = n * (-0.5 + n*(2.0/3.0+n*(-37.0/96.0+n*(1.0/360.0+n*(81.0/512.0+n*(-96199.0/604800.0))))))
	op.utg[1] = n2 * (-1.0/48.0 + n*(-1.0/15.0+n*(437.0/1440.0+n*(-46.0/105.0+n*(1118711.0/3870720.0)))))
	op.utg[2] = n3 * (-17.0/480.0 + n*(37.0/840.0+n*(-209.0/4480.0+n*(5569.0/90720.0))))
	op.utg[3] = n4 * (-4397.0/161280.0 + n*(11.0/504.0+n*(-830251.0/7257600.0)))
	op.utg[4] = n5 * (-4583.0/161280.0 + n*(108847.0/3991680.0))
	op.utg[5] = n6 * (-20648693.0 / 638668800.0)

	op.gtu[0] = n * (0.5 + n*(-2.0/3.0+n*(5.0/16.0+n*(41.0/180.0+n*(-127.0/288.0+n*(7891.0/37800.0))))))
	op.gtu[1] = n2 * (13.0/48.0 + n*(-3.0/5.0+n*(557.0/1440.0+n*(281.0/630.0+n*(-1983433.0/1935360.0)))))
	op.gtu[2] = n3 * (61.0/240.0 + n*(-103.0/140.0+n*(15061.0/26880.0+n*(167603.0/181440.0))))
	op.gtu[3] = n4 * (49561.0/161280.0 + n*(-179.0/168.0+n*(6601661.0/7257600.0)))
	op.gtu[4] = n5 * (34729.0/80640.0 + n*(-3418889.0/1995840.0))
	op.gtu[5] = n6 * (212378941.0 / 319334400.0)

	return nil
}

// Forward Operation
func (op *Tmerc) Forward(lp *core.CoordLP) (*core.CoordXY, error) {
	if op.useExact && op.System.Ellipsoid.Es > 0 {
		return op.exactForward(lp)
	} else if op.System.Ellipsoid.Es == 0 {
		return op.sphericalForward(lp)
	} else {
		return op.approxForward(lp)
	}
}

// Inverse Operation
func (op *Tmerc) Inverse(xy *core.CoordXY) (*core.CoordLP, error) {
	if op.useExact && op.System.Ellipsoid.Es > 0 {
		return op.exactInverse(xy)
	} else if op.System.Ellipsoid.Es == 0 {
		return op.sphericalInverse(xy)
	} else {
		return op.approxInverse(xy)
	}
}

// Approximate ellipsoidal forward (Evenden/Snyder)
func (op *Tmerc) approxForward(lp *core.CoordLP) (*core.CoordXY, error) {
	xy := &core.CoordXY{}

	sinphi := math.Sin(lp.Phi)
	cosphi := math.Cos(lp.Phi)
	var t float64
	if math.Abs(cosphi) > 1e-10 {
		t = sinphi / cosphi
	} else {
		t = 0
	}
	t *= t
	al := cosphi * lp.Lam
	als := al * al
	al /= math.Sqrt(1.0 - op.System.Ellipsoid.Es*sinphi*sinphi)
	n := op.esp * cosphi * cosphi

	xy.X = op.System.K0 * al * (FC1 + FC3*als*(1.0-t+n+FC5*als*(5.0+t*(t-18.0)+n*(14.0-58.0*t)+FC7*als*(61.0+t*(t*(179.0-t)-479.0)))))
	xy.Y = op.System.K0 * (support.Mlfn(lp.Phi, sinphi, cosphi, op.en) - op.ml0 + sinphi*al*lp.Lam*FC2*(1.0+FC4*als*(5.0-t+n*(9.0+4.0*n)+FC6*als*(61.0+t*(t-58.0)+n*(270.0-330.0*t)+FC8*als*(1385.0+t*(t*(543.0-t)-3111.0))))))

	return xy, nil
}

// Spherical forward
func (op *Tmerc) sphericalForward(lp *core.CoordLP) (*core.CoordXY, error) {
	xy := &core.CoordXY{}

	cosphi := math.Cos(lp.Phi)
	b := cosphi * math.Sin(lp.Lam)

	if math.Abs(math.Abs(b)-1.0) <= EPS10 {
		return xy, errors.New("point projects to infinity")
	}

	xy.X = op.ml0 * math.Log((1.0+b)/(1.0-b))
	xy.Y = cosphi * math.Cos(lp.Lam) / math.Sqrt(1.0-b*b)

	b = math.Abs(xy.Y)
	if cosphi == 1 && (lp.Lam < -math.Pi/2 || lp.Lam > math.Pi/2) {
		xy.Y = math.Pi
	} else if b >= 1.0 {
		if (b - 1.0) > EPS10 {
			return xy, errors.New("point projects outside domain")
		} else {
			xy.Y = 0.0
		}
	} else {
		xy.Y = math.Acos(xy.Y)
	}

	if lp.Phi < 0.0 {
		xy.Y = -xy.Y
	}
	xy.Y = op.esp * (xy.Y - op.System.Phi0)

	return xy, nil
}

// Exact ellipsoidal forward (Poder/Engsager)
func (op *Tmerc) exactForward(lp *core.CoordLP) (*core.CoordXY, error) {
	xy := &core.CoordXY{}

	Cn := op.auxlatConvert(lp.Phi, op.cbg[:])

	sinCn := math.Sin(Cn)
	cosCn := math.Cos(Cn)
	sinCe := math.Sin(lp.Lam)
	cosCe := math.Cos(lp.Lam)

	cosLnCosCe := cosCn * cosCe
	Cn = math.Atan2(sinCn, cosLnCosCe)

	invDenomTanCe := 1.0 / math.Hypot(sinCn, cosLnCosCe)
	tanCe := sinCe * cosCn * invDenomTanCe

	Ce := math.Asinh(tanCe)

	twoInvDenomTanCe := 2 * invDenomTanCe
	twoInvDenomTanCeSquare := twoInvDenomTanCe * invDenomTanCe

	tmpR := cosLnCosCe * twoInvDenomTanCeSquare
	sinArgR := sinCn * tmpR
	cosArgR := cosLnCosCe*tmpR - 1

	sinhArgI := tanCe * twoInvDenomTanCe
	coshArgI := twoInvDenomTanCeSquare - 1

	var dCn, dCe float64
	Cn += support.ClenshawCompl(op.gtu[:], sinArgR, cosArgR, sinhArgI, coshArgI, &dCn, &dCe)
	Ce += dCe

	if math.Abs(Ce) > 2.623395162778 {
		xy.X = math.Inf(1)
		xy.Y = math.Inf(1)
		return xy, errors.New("longitude outside projection domain")
	}

	xy.Y = op.Qn*Cn + op.Zb
	xy.X = op.Qn * Ce

	return xy, nil
}

// Approximate ellipsoidal inverse
func (op *Tmerc) approxInverse(xy *core.CoordXY) (*core.CoordLP, error) {
	lp := &core.CoordLP{}

	lp.Phi, _ = support.InvMlfn(op.ml0+xy.Y/op.System.K0, op.System.Ellipsoid.Es, op.en)
	if math.Abs(lp.Phi) >= math.Pi/2 {
		if xy.Y < 0.0 {
			lp.Phi = -math.Pi / 2
		} else {
			lp.Phi = math.Pi / 2
		}
		lp.Lam = 0.0
	} else {
		sinphi := math.Sin(lp.Phi)
		cosphi := math.Cos(lp.Phi)
		var t float64
		if math.Abs(cosphi) > 1e-10 {
			t = sinphi / cosphi
		} else {
			t = 0.0
		}
		n := op.esp * cosphi * cosphi
		con := 1.0 - op.System.Ellipsoid.Es*sinphi*sinphi
		d := xy.X * math.Sqrt(con) / op.System.K0
		con *= t
		t *= t
		ds := d * d
		lp.Phi -= (con * d / cosphi) * (FC2 * (1.0 - FC4*ds*(5.0+t*3.0-n*9.0*t+n-n*t*4.0-FC6*ds*(61.0+t*90.0-t*252.0*t+45.0*t*t+46.0*n-n*252.0*t-3.0*n*n))))
		lp.Lam = d * (FC1 - FC3*ds*(1.0+2.0*t+n-FC5*ds*(5.0+t*28.0+n*24.0+t*t*6.0+n*t*8.0+n*n-FC7*ds*(61.0+t*662.0+t*t*1320.0+t*t*t*720.0)))) / cosphi
	}

	return lp, nil
}

// Spherical inverse
func (op *Tmerc) sphericalInverse(xy *core.CoordXY) (*core.CoordLP, error) {
	lp := &core.CoordLP{}

	h := math.Exp(xy.X / op.esp)
	if h == 0 {
		return lp, errors.New("point projects to infinity")
	}
	g := 0.5 * (h - 1.0/h)
	D := op.System.Phi0 + xy.Y/op.esp
	h = math.Cos(D)
	lp.Phi = math.Asin(math.Sqrt((1.0 - h*h) / (1.0 + g*g)))

	lp.Phi = math.Copysign(lp.Phi, D)

	if g != 0.0 || h != 0.0 {
		lp.Lam = math.Atan2(g, h)
	} else {
		lp.Lam = 0.0
	}

	return lp, nil
}

// Exact ellipsoidal inverse
func (op *Tmerc) exactInverse(xy *core.CoordXY) (*core.CoordLP, error) {
	lp := &core.CoordLP{}

	Cn := (xy.Y - op.Zb) / op.Qn
	Ce := xy.X / op.Qn

	if math.Abs(Ce) > 2.623395162778 {
		return &core.CoordLP{Lam: 0, Phi: math.Copysign(math.Pi/2, xy.Y)}, nil
	}

	sinArgR := math.Sin(2 * Cn)
	cosArgR := math.Cos(2 * Cn)

	exp2Ce := math.Exp(2 * Ce)
	halfInvExp2Ce := 0.5 / exp2Ce
	sinhArgI := 0.5*exp2Ce - halfInvExp2Ce
	coshArgI := 0.5*exp2Ce + halfInvExp2Ce

	var dCn, dCe float64
	Cn += support.ClenshawCompl(op.utg[:], sinArgR, cosArgR, sinhArgI, coshArgI, &dCn, &dCe)
	Ce += dCe

	sinCn := math.Sin(Cn)
	cosCn := math.Cos(Cn)

	Ce = Ce * cosCn
	Cn = math.Atan2(sinCn*math.Cosh(Ce), cosCn*math.Cos(Ce))

	lp = &core.CoordLP{
		Lam: math.Asin(math.Tanh(Ce) / cosCn),
		Phi: op.auxlatConvert(Cn, op.cgb[:]),
	}

	return lp, nil
}

// auxlatConvert converts between latitudes using series coefficients
func (op *Tmerc) auxlatConvert(phi float64, coeff []float64) float64 {
	result := phi
	for i := 0; i < len(coeff) && i < 6; i++ {
		k := 2 * (i + 1)
		result += coeff[i] * math.Sin(float64(k)*phi)
	}
	return result
}
