package firebook

import (
	"fmt"
	"math"
	"strings"
)

// The operational cycle plate of "recharger-ou-pas": a buffer is defined by
// its flow rules, not its size. The upper panel drives a flow-neutral real
// portfolio index through an early bear market, a gradual recovery and calm
// expansion; the lower panel runs the exact closed-form state machine over
// that index (hysteresis entry at -15 %, exit at -10 %, refill at +20 %/yr
// only once back within -5 % of the peak, and active melting to zero from
// year 10 onward).

const (
	bufCycleYears      = 14
	bufCycleStepsPerYr = 10    // dt = 0.1 year
	bufCycleInit       = 2.5   // starting buffer, in years of withdrawals
	bufCycleCap        = 2.5   // target cap, in years of withdrawals
	bufCycleTrigger    = -0.15 // drawdown threshold that arms buffer consumption
	bufCycleExit       = -0.10 // hysteresis threshold that returns spending to the portfolio
	bufCycleRefillDD   = -0.05 // calm threshold: refill only when drawdown >= -5 %
	bufCycleRefillRate = 0.20  // progressive refill: +20 % of annual withdrawal per year
	bufCycleStopYear   = 10.0  // year when refilling stops and remaining buffer melts first
)

type bufCycleState int

const (
	bufStateHold bufCycleState = iota
	bufStateDraw
	bufStateRefill
	bufStateMelt
)

type bufCyclePoint struct {
	t     float64
	index float64
	peak  float64
	dd    float64 // fraction <= 0
	buf   float64 // years of withdrawals
	state bufCycleState
}

// bufCycleKeyframes defines the stylised flow-neutral real portfolio index
// (initial real high = 100 at year 1) so every threshold (-15 % = 85,
// -10 % = 90, -5 % = 95, new high = 100) reads directly off the scale.
var bufCycleKeyframes = [][2]float64{
	{0.0, 97.0},
	{1.0, 100.0},
	{2.0, 93.0},
	{2.7, 85.0},  // -15 % trigger
	{3.5, 72.0},  // -28 % trough
	{4.1, 85.0},  // back above -15 %, stays on buffer via hysteresis
	{4.5, 90.0},  // -10 % hysteresis exit
	{5.5, 95.0},  // -5 % calm refill resumes
	{6.5, 100.0}, // regains prior real high
	{8.0, 110.0},
	{10.0, 120.0}, // year 10: stop refilling, melt remaining buffer
	{12.0, 128.0},
	{14.0, 136.0},
}

func bufCycleIndex(t float64) float64 {
	kf := bufCycleKeyframes
	if t <= kf[0][0] {
		return kf[0][1]
	}
	for i := 1; i < len(kf); i++ {
		if t <= kf[i][0] {
			u := (t - kf[i-1][0]) / (kf[i][0] - kf[i-1][0])
			return kf[i-1][1] + u*(kf[i][1]-kf[i-1][1])
		}
	}
	return kf[len(kf)-1][1]
}

// bufCycleRun executes the closed-form buffer state machine on [0, 14] at
// dt = 0.1 yr assuming 0 % real return on the buffer sleeve.
func bufCycleRun() []bufCyclePoint {
	const eps = 1e-9
	n := bufCycleYears*bufCycleStepsPerYr + 1
	dt := 1.0 / float64(bufCycleStepsPerYr)
	out := make([]bufCyclePoint, n)

	peak := bufCycleIndex(0)
	buf := bufCycleInit
	drawing := false

	for i := 0; i < n; i++ {
		t := float64(i) * dt
		idx := bufCycleIndex(t)
		if idx > peak {
			peak = idx
		}
		dd := idx/peak - 1

		var st bufCycleState
		if t >= bufCycleStopYear-eps {
			drawing = false
			if buf > eps {
				st = bufStateMelt
			} else {
				st = bufStateHold
			}
		} else {
			if drawing {
				if dd >= bufCycleExit-eps {
					drawing = false
				}
			} else if dd <= bufCycleTrigger+eps && buf > eps {
				drawing = true
			}
			switch {
			case drawing && buf > eps:
				st = bufStateDraw
			case dd >= bufCycleRefillDD-eps && buf < bufCycleCap-eps:
				st = bufStateRefill
			default:
				st = bufStateHold
			}
		}

		out[i] = bufCyclePoint{t: t, index: idx, peak: peak, dd: dd, buf: buf, state: st}

		// Advance buffer across [t, t+dt] using the regime active at t.
		switch st {
		case bufStateDraw, bufStateMelt:
			buf = math.Max(0, buf-dt)
		case bufStateRefill:
			buf = math.Min(bufCycleCap, buf+bufCycleRefillRate*dt)
		}
	}
	return out
}

func figBufferCycle() string {
	pts := bufCycleRun()
	const (
		x0, x1         = 66.0, 652.0
		topHi, topBot  = 104.0, 232.0
		botHi, botBot  = 278.0, 386.0
		tDraw0, tDraw1 = 2.7, 4.5
		tRef0, tRef1   = 5.5, 10.0
	)
	xs := figScale{Min: 0, Max: float64(bufCycleYears), Px0: x0, Px1: x1}
	ysTop := figScale{Min: 60, Max: 140, Px0: topBot, Px1: topHi}
	ysBot := figScale{Min: 0, Max: 3.0, Px0: botBot, Px1: botHi}

	// Locate exact melt-out time and key readings from the simulated path.
	bufAt := func(year float64) float64 {
		i := int(math.Round(year * float64(bufCycleStepsPerYr)))
		if i < 0 {
			i = 0
		}
		if i >= len(pts) {
			i = len(pts) - 1
		}
		return pts[i].buf
	}
	tZero := float64(bufCycleYears)
	for _, p := range pts {
		if p.t >= bufCycleStopYear && p.buf <= 1e-6 {
			tZero = p.t
			break
		}
	}

	var b strings.Builder
	b.WriteString(plateHead("règles de flux du buffer", "Consommer sur seuil, recharger au calme, puis laisser fondre"))
	b.WriteString(plateDeck(
		"Cycle opérationnel sur 14 ans : déclencheur hors flux (" + figMinus + "15 % / " + figMinus + "10 %), recharge +20 % et extinction à l'an 10"))

	// Shared background regime bands in both panels.
	redWash := mixHex("#fffdf9", figBad, 0.11)
	greenWash := mixHex("#fffdf9", figGreen, 0.09)
	amberWash := mixHex("#fffdf9", figAccent, 0.11)

	for _, band := range [][2]float64{{topHi, topBot}, {botHi, botBot}} {
		h := band[1] - band[0]
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
			xs.Map(tDraw0), band[0], xs.Map(tDraw1)-xs.Map(tDraw0), h, redWash)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
			xs.Map(tRef0), band[0], xs.Map(tRef1)-xs.Map(tRef0), h, greenWash)
	}
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		xs.Map(bufCycleStopYear), botHi, xs.Map(tZero)-xs.Map(bufCycleStopYear), botBot-botHi, amberWash)

	// --- Upper panel: flow-neutral real portfolio index ---
	b.WriteString(sTxt(24, 90, 10.5, figInk, "start", "600", "Valeur de part réelle hors flux"))
	b.WriteString(sTxt(202, 90, 9.5, figMuted, "start", "400", "indice du portefeuille (sommet initial = 100)"))
	axisTicks(&b, ysTop, []float64{60, 80, 100, 120, 140}, 0, "", x0, x1, false)
	b.WriteString(line(x0, topBot, x1, topBot, figRule, 1))

	// Local threshold reference lines during the drawdown / recovery window.
	b.WriteString(dashLine(xs.Map(1.0), ysTop.Map(85), xs.Map(4.5), ysTop.Map(85), figBad, 1, "3 3"))
	b.WriteString(dashLine(xs.Map(1.0), ysTop.Map(90), xs.Map(5.2), ysTop.Map(90), figBlue, 1, "3 3"))
	b.WriteString(dashLine(xs.Map(1.0), ysTop.Map(95), xs.Map(6.2), ysTop.Map(95), figGreen, 1, "3 3"))

	topPts := make([][2]float64, len(pts))
	for i, p := range pts {
		topPts[i] = [2]float64{xs.Map(p.t), ysTop.Map(p.index)}
	}
	b.WriteString(poly(topPts, figInk, 2.3, ""))

	// Key event dots on the index curve.
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.8" fill="%s"/>`, xs.Map(tDraw0), ysTop.Map(85), figBad)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.8" fill="%s"/>`, xs.Map(tDraw1), ysTop.Map(90), figBlue)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.8" fill="%s"/>`, xs.Map(tRef0), ysTop.Map(95), figGreen)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s"/>`, xs.Map(6.5), ysTop.Map(100), figGreen)

	// Upper-panel regime labels in open space.
	b.WriteString(sTxt(xs.Map(3.6), topHi+15, 9.5, figBad, "middle", "600", "on vit sur le buffer"))
	b.WriteString(sTxt(xs.Map(3.6), topHi+27, 8.5, figBad, "middle", "400", "seuil "+figMinus+"15 %"))

	b.WriteString(sTxt(xs.Map(7.75), topHi+15, 9.5, figGreen, "middle", "600", "recharge en terrain calme (+20 %)"))
	b.WriteString(sTxt(xs.Map(7.75), topHi+27, 8.5, figGreen, "middle", "400", "au-dessus de "+figMinus+"5 %, puis nouveaux sommets"))

	// Threshold callouts clear of the curve.
	b.WriteString(sTxt(xs.Map(2.5), ysTop.Map(85)+14, 8.5, figBad, "end", "600", "entrée "+figMinus+"15 %"))
	b.WriteString(line(xs.Map(tDraw1), ysTop.Map(90)+4, xs.Map(tDraw1)+6, ysTop.Map(72), figBlue, 0.9))
	b.WriteString(sTxt(xs.Map(tDraw1)+9, ysTop.Map(72)+3, 8.5, figBlue, "start", "600", "an 4,5 : sortie "+figMinus+"10 %"))
	b.WriteString(sTxt(xs.Map(tDraw1)+9, ysTop.Map(72)+14, 8.5, figMuted, "start", "400", "retour sur le portefeuille"))

	// --- Lower panel: buffer level (years of spending) ---
	b.WriteString(sTxt(24, 264, 10.5, figInk, "start", "600", "Niveau du buffer"))
	b.WriteString(sTxt(132, 264, 9.5, figMuted, "start", "400", "en années de prélèvements (0 à 3 ans)"))
	axisTicks(&b, ysBot, []float64{0, 1, 2, 3}, 0, "", x0, x1, false)
	b.WriteString(line(x0, botBot, x1, botBot, figRule, 1))

	// Area under buffer curve + crisp stroke.
	botPts := make([][2]float64, len(pts))
	var area strings.Builder
	fmt.Fprintf(&area, "M %.1f,%.1f", xs.Map(0), botBot)
	for i, p := range pts {
		px, py := xs.Map(p.t), ysBot.Map(p.buf)
		botPts[i] = [2]float64{px, py}
		fmt.Fprintf(&area, " L %.1f,%.1f", px, py)
	}
	fmt.Fprintf(&area, " L %.1f,%.1f Z", xs.Map(float64(bufCycleYears)), botBot)
	fmt.Fprintf(&b, `<path d="%s" fill="%s"/>`, area.String(), mixHex("#fffdf9", figBlue, 0.14))
	b.WriteString(poly(botPts, figBlue, 2.4, ""))

	// Key buffer milestones.
	bLow := bufAt(tDraw1)
	bPeak10 := bufAt(bufCycleStopYear)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`, xs.Map(0), ysBot.Map(bufCycleInit), figBlue)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`, xs.Map(tDraw1), ysBot.Map(bLow), figBad)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`, xs.Map(bufCycleStopYear), ysBot.Map(bPeak10), figDeep)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`, xs.Map(tZero), ysBot.Map(0), figAccent)

	b.WriteString(mTxt(xs.Map(0)+8, ysBot.Map(bufCycleInit)-6, 9.5, figBlue, "start", "600", frNum(bufCycleInit, 1)+" ans"))
	b.WriteString(mTxt(xs.Map(tDraw1)+6, ysBot.Map(bLow)+15, 9.5, figBad, "start", "600", frNum(bLow, 1)+" an"))
	b.WriteString(sTxt(xs.Map(5.25), ysBot.Map(bLow)-9, 8.5, figMuted, "middle", "400", "zone morte"))
	b.WriteString(mTxt(xs.Map(bufCycleStopYear)-8, ysBot.Map(bPeak10)-8, 9.5, figDeep, "end", "600", frNum(bPeak10, 1)+" an"))
	b.WriteString(sTxt(xs.Map(tZero)+8, ysBot.Map(0)-8, 8.5, figAccent, "start", "600", "éteint à l'an "+frNum(tZero, 1)))

	// Year 10 stop-refill vertical rule spanning both panels.
	xStop := xs.Map(bufCycleStopYear)
	b.WriteString(dashLine(xStop, topHi-4, xStop, botBot, figDeep, 1.3, "4 3"))
	b.WriteString(sTxt(xStop+8, botHi+15, 9.5, figDeep, "start", "600", "An 10 : arrêt des recharges"))
	b.WriteString(sTxt(xStop+8, botHi+27, 8.5, figDeep, "start", "400", "(buffer fondant → 0)"))

	// Shared time axis under the lower panel.
	axisTicks(&b, xs, []float64{0, 2, 4, 6, 8, 10, 12, 14}, 0, "", botBot, botBot, true)
	b.WriteString(sTxt((x0+x1)/2, botBot+34, 10.5, figMuted, "middle", "400", "années de retraite"))

	b.WriteString(plateConclusion(442,
		"L'hystérésis évite les allers-retours, la zone morte interdit de recharger en baisse, et l'an 10 éteint le coût d'opportunité."))
	b.WriteString(plateFoot(462, []string{
		"Modèle fermé (pas de 0,1 an, rendement réel du buffer supposé nul) : déclenchement à " + figMinus + "15 %, sortie à " + figMinus + "10 % (hystérésis).",
		"Recharge progressive (+20 % au-dessus du retrait) uniquement au-dessus de " + figMinus + "5 % du sommet ; passé l'an 10, le solde fond en priorité.",
	}))
	return svg(680, 492, b.String())
}
