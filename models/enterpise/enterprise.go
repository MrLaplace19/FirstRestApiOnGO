package enterpice

import (
	"companyminers/models/equiments"
	models "companyminers/models/miners"
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

var Miners_sell = map[models.MinerType]int64{
	models.MinerTypeLittle:  5,
	models.MinerTypeDefault: 50,
	models.MinerTypeSuper:   450,
}

type Enterprice struct {
	Balance    atomic.Int64
	Equipments equiments.Equiments
	ListWorker map[uuid.UUID]models.Miner
	AllWorker  map[models.MinerType]int64
	mx         *sync.RWMutex
	ctx        context.Context
	ctx_cancel context.CancelFunc
}

func NewEnterprice() *Enterprice {
	ls := make(map[uuid.UUID]models.Miner)
	mx_c := &sync.RWMutex{}
	ctx_c, ctxc_c := context.WithCancel(context.Background())
	e := Enterprice{
		mx:         mx_c,
		ctx:        ctx_c,
		ctx_cancel: ctxc_c,
		ListWorker: ls,
		AllWorker:  make(map[models.MinerType]int64),
		Equipments: equiments.Equiments{},
	}
	return &e
}

func (e *Enterprice) RunPassiveEnterprice() {
	timer := time.NewTicker(1 * time.Second)

	for {
		select {
		case <-e.ctx.Done():
			return
		case <-timer.C:
			e.Balance.Add(1)
			fmt.Println("New BALANCE: ", e.Balance.Load())
		}
	}
}

func (e *Enterprice) BuyMiner(minerType models.MinerType) (models.MinerInfo, error) {
	price, ok := Miners_sell[minerType]
	if !ok {
		return models.MinerInfo{}, fmt.Errorf("Нет такого шахтёра ", minerType)
	}

	e.mx.Lock()
	defer e.mx.Unlock()

	if e.Balance.Load() < price {
		return models.MinerInfo{}, fmt.Errorf("Недостатосно средств ", price)
	}

	var m models.Miner
	switch minerType {
	case models.MinerTypeLittle:
		m = models.CreateLittelMiner()
	case models.MinerTypeDefault:
		m = models.CreateDefMiner()
	case models.MinerTypeSuper:
		m = models.CreateSuperMiner()
	default:
		return models.MinerInfo{}, fmt.Errorf("Нет такого шахтёра ", minerType)
	}

	info := m.Info()
	e.ListWorker[info.Id] = m
	e.AllWorker[minerType]++
	e.Balance.Add(-price)

	ch := m.Run(e.ctx)

	go func() {
		for coal := range ch {
			e.Balance.Add(int64(coal))
			fmt.Printf("Шахтёр %v добыл %v угля \n", info.Id, coal)
		}

		e.mx.Lock()
		delete(e.ListWorker, info.Id)
		e.mx.Unlock()
		fmt.Printf("Шахтёр %v закончил работу \n", info.Id)
	}()

	fmt.Println("Шахтёр прибыл ", info.Id)

	return info, nil
}

func (e *Enterprice) BuyEquiment(equiment equiments.EquimentType) error {
	e.mx.Lock()
	defer e.mx.Unlock()
	switch equiment {
	case equiments.EquimentTypePix:
		if e.Balance.Load() < equiments.Pix_buy {
			return fmt.Errorf("Недостатосно средств ", equiments.Pix_buy)
		}
		e.Equipments.BuyPix()
		e.Balance.Add(-equiments.Pix_buy)
	case equiments.EquimentTypeVen:
		if e.Balance.Load() < equiments.Ven_buy {
			return fmt.Errorf("Недостатосно средств ", equiments.Ven_buy)
		}
		e.Equipments.BuyVen()
		e.Balance.Add(-equiments.Ven_buy)
	case equiments.EquimentTypeTroll:
		if e.Balance.Load() < equiments.Troll_buy {
			return fmt.Errorf("Недостатосно средств ", equiments.Troll_buy)
		}
		e.Equipments.BuyTrol()
		e.Balance.Add(-equiments.Troll_buy)
	default:
		return fmt.Errorf("Нет такого оборудования ", equiment)
	}
	return nil
}

func (e *Enterprice) GameFinish() bool {
	e.mx.RLock()
	defer e.mx.RUnlock()
	return (e.Equipments.Pix && e.Equipments.Ven && e.Equipments.Troll)
}

func (e *Enterprice) StopEnterprice() {
	fmt.Println("Игра окончена")
	e.ctx_cancel()
	fmt.Println("...все рабочие процессы остановлены.")
}
