package pet

import (
	"sync"
	"time"
)

type Pet struct {
	Type           string
	Name           string
	Hunger         int
	Happiness      int
	Energy         int
	Mood           string
	stopChan       chan bool
	mu             sync.Mutex
	isSleeping     bool
	sleepStartTime time.Time
	WakeMessage    string
}

func NewPet(name, petType string) *Pet {
	return &Pet{
		Name:      name,
		Type:      petType,
		Mood:      "happy",
		Happiness: 100,
		Hunger:    100,
		Energy:    100,
	}
}

func (p *Pet) Feed() string {
	p.Hunger += 10
	if p.Hunger > 100 {
		p.Hunger = 100
	}
	p.Happiness += 10
	if p.Happiness > 100 {
		p.Happiness = 100
	}

	if p.Hunger >= 100 {
		return "I'm full!"
	} else {
		return "Yummy!"
	}
}

func (p *Pet) Play() {
	p.Happiness += 10
	if p.Happiness > 100 {
		p.Happiness = 100
	}
	p.Energy -= 10
	if p.Energy < 0 {
		p.Energy = 0
	}
}

func (p *Pet) Sleep() string {
	p.isSleeping = true
	p.sleepStartTime = time.Now()
	p.Energy += 10
	if p.Energy > 100 {
		p.Energy = 100
	}
	p.Hunger -= 10
	if p.Hunger > 100 {
		p.Hunger = 100
	}

	if p.Energy >= 100 {
		return "I'm not tired!"
	} else {
		return "ZzZz..."
	}
}

func (p *Pet) Pet() {
	p.Happiness += 10
	if p.Happiness > 100 {
		p.Happiness = 100
	}
}

func (p *Pet) UpdateMood() {
	if p.Energy <= 0 {
		p.Mood = "asleep"
		if !p.isSleeping {
			p.isSleeping = true
			p.sleepStartTime = time.Now()
		}
	} else if p.Happiness >= 70 {
		p.Mood = "happy"
		p.isSleeping = false
	} else {
		p.Mood = "unhappy"
		p.isSleeping = false
	}
}

func (p *Pet) GetMood() string {
	p.UpdateMood()
	return p.Mood
}

func (p *Pet) StartAutoUpdate() {
	p.stopChan = make(chan bool)

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				p.autoUpdate()
			case <-p.stopChan:
				return
			}
		}
	}()
}

func (p *Pet) StopAutoUpdate() {
	if p.stopChan != nil {
		close(p.stopChan)
	}
}

func (p *Pet) autoUpdate() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.Hunger -= 1
	p.Happiness -= 1
	p.Energy -= 1

	if p.Hunger < 0 {
		p.Hunger = 0
	}
	if p.Happiness < 0 {
		p.Happiness = 0
	}
	if p.Energy < 0 {
		p.Energy = 0
	}


	if p.isSleeping && time.Since(p.sleepStartTime) > 5*time.Minute {
		p.isSleeping = false
		p.Energy = 100
		p.WakeMessage = "I'm awake!"
	}
}
