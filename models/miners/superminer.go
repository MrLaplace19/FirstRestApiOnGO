package models

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

type SuperMiner struct {
	Id       uuid.UUID
	Power    *atomic.Int64
	Energy   *atomic.Int64
	Interval time.Duration
}

func CreateSuperMiner() *SuperMiner {
	const (
		energy = 60
		power  = 10
		tm     = 1 * time.Second
	)

	pa := &atomic.Int64{}
	ea := &atomic.Int64{}

	pa.Add(power)
	ea.Add(energy)

	s := SuperMiner{
		Id:       uuid.New(),
		Power:    pa,
		Energy:   ea,
		Interval: tm,
	}

	return &s
}

func (s *SuperMiner) Run(ctx context.Context) <-chan Coal {
	ch := make(chan Coal)
	fmt.Println("Майнер начал работу \n", s.Id)
	go func() {
		defer func() {
			close(ch)
			fmt.Printf("Супер майнер %v закончил работу", s.Id)
		}()

		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(s.Interval):
			}

			select {
			case <-ctx.Done():
				return
			case ch <- Coal(s.Power.Load()):
				s.Power.Add(3)
				if new := s.Energy.Add(-1); new < 0 {
					return
				}
			}
		}
	}()

	return ch
}

func (s *SuperMiner) Info() MinerInfo {

	info := MinerInfo{
		Id:     s.Id,
		Class:  MinerTypeSuper,
		Energy: Coal(s.Energy.Load()),
		Power:  Coal(s.Power.Load()),
	}
	return info
}
