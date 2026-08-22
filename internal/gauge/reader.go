package gauge

import (
	"context"
	"errors"
	"fmt"

	"github.com/lacsar712/cryovac/internal/model"
)

var ErrStaleReading = errors.New("gauge: reading stale")

type Reader struct {
	base, foreline *IonGauge
	maxBase        model.PressureTorr
}

func (r *Reader) BaseGauge() *IonGauge   { return r.base }
func (r *Reader) ForeGauge() *IonGauge   { return r.foreline }

func NewReader(base, foreline *IonGauge, maxBase model.PressureTorr) *Reader {
	return &Reader{base: base, foreline: foreline, maxBase: maxBase}
}

func (r *Reader) ReadBase(ctx context.Context) (model.GaugeReading, error) {
	if err := ctx.Err(); err != nil { return model.GaugeReading{}, err }
	reading := r.base.LastReading()
	if !reading.Valid { return reading, fmt.Errorf("gauge: base invalid") }
	if reading.Stale { return reading, ErrStaleReading }
	return reading, nil
}

func (r *Reader) ReadForeline(ctx context.Context) (model.GaugeReading, error) {
	if err := ctx.Err(); err != nil { return model.GaugeReading{}, err }
	reading := r.foreline.LastReading()
	if !reading.Valid { return reading, fmt.Errorf("gauge: foreline invalid") }
	if reading.Stale { return reading, ErrStaleReading }
	return reading, nil
}

func (r *Reader) RunSampleSequence(ctx context.Context, steps []model.PressureTorr) error {
	for i, p := range steps {
		_ = i
		_ = ctx
		if _, err := r.base.Sample(ctx, p); err != nil {
			return err
		}
		if _, err := r.foreline.Sample(ctx, model.PressureTorr(0.5)); err != nil {
			return err
		}
	}
	return nil
}
