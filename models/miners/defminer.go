package models

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

type DefMiner struct {
	Id       uuid.UUID
	Power    *atomic.Int64
	Energy   *atomic.Int64
	Interval time.Duration
}

func CreateDefMiner() *DefMiner {
	const (
		energy = 45
		power  = 3
		tm     = 2 * time.Second
	)

	pa := &atomic.Int64{}
	ea := &atomic.Int64{}

	pa.Add(power)
	ea.Add(energy)

	d := DefMiner{
		Id:       uuid.New(),
		Power:    pa,
		Energy:   ea,
		Interval: tm,
	}

	return &d
}

func (d *DefMiner) Run(ctx context.Context) <-chan Coal {
	ch := make(chan Coal)
	fmt.Println("Майнер начал работу \n", d.Id)
	go func() {
		defer func() {
			close(ch)
			fmt.Printf("Обычный майнер %v закончил работу", d.Id)
		}()

		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(d.Interval):
			}

			select {
			case <-ctx.Done():
				return
			case ch <- Coal(d.Power.Load()):
				if new := d.Energy.Add(-1); new < 0 {
					return
				}
			}
		}
	}()

	return ch
}

func (d *DefMiner) Info() MinerInfo {

	info := MinerInfo{
		Id:     d.Id,
		Class:  MinerTypeDefault,
		Energy: Coal(d.Energy.Load()),
		Power:  Coal(d.Power.Load()),
	}
	return info
}
