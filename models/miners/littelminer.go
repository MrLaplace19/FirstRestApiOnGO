package models

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"sync/atomic"
	"time"
)

type LittleMiner struct {
	Id       uuid.UUID
	Energy   *atomic.Int64
	Power    *atomic.Int64
	Interval time.Duration
}

func CreateLittelMiner() *LittleMiner {
	const (
		energy = 30
		timer  = 3 * time.Second
		power  = 1
	)

	pa := &atomic.Int64{}
	ea := &atomic.Int64{}

	pa.Add(power)
	ea.Add(energy)

	l := LittleMiner{
		Id:       uuid.New(),
		Energy:   ea,
		Power:    pa,
		Interval: timer,
	}

	return &l
}

func (l *LittleMiner) Run(ctx context.Context) <-chan Coal {
	ch := make(chan Coal)
	fmt.Println("Майнер начал работу \n", l.Id)
	go func() {
		defer func() {
			close(ch)
			fmt.Printf("Майнер %v начал работу", l.Id)
		}()

		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(l.Interval):
			}

			select {
			case <-ctx.Done():
				return
			case ch <- Coal(l.Power.Load()):
				if new := l.Energy.Add(-1); new < 0 {
					return
				}
			}
		}
	}()
	return ch
}

func (l *LittleMiner) Info() MinerInfo {

	info := MinerInfo{
		Id:     l.Id,
		Class:  MinerTypeLittle,
		Energy: Coal(l.Energy.Load()),
		Power:  Coal(l.Power.Load()),
	}
	return info
}
