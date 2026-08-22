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
	maxBase model.PressureTorr
}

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
