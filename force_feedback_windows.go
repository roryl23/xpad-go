//go:build windows

package xpad

import "time"

// UploadRumble stores a rumble effect and returns its effect ID.
func (d *Device) UploadRumble(effect RumbleEffect) (int16, error) {
	device, err := xinputDeviceFor(d)
	if err != nil {
		return 0, err
	}

	device.mu.Lock()
	defer device.mu.Unlock()

	if device.effects == nil {
		device.effects = make(map[int16]RumbleEffect)
	}

	id := effect.ID
	if id == FFNewEffect {
		id = device.nextEffectID
		device.nextEffectID++
	}
	effect.ID = id
	device.effects[id] = effect
	return id, nil
}

// EraseEffect removes a previously uploaded rumble effect.
func (d *Device) EraseEffect(id int16) error {
	device, err := xinputDeviceFor(d)
	if err != nil {
		return err
	}

	device.mu.Lock()
	delete(device.effects, id)
	device.mu.Unlock()
	return nil
}

// PlayEffect starts an uploaded rumble effect. Use repeat=0 to stop vibration.
func (d *Device) PlayEffect(id int16, repeat int32) error {
	device, err := xinputDeviceFor(d)
	if err != nil {
		return err
	}
	return device.playEffect(id, repeat)
}

// StopEffect stops controller vibration.
func (d *Device) StopEffect(id int16) error {
	return d.PlayEffect(id, 0)
}

// SetGain is not supported by XInput.
func (d *Device) SetGain(value uint16) error {
	if _, err := xinputDeviceFor(d); err != nil {
		return err
	}
	return ErrNotImplemented
}

// SetAutocenter is not supported by XInput.
func (d *Device) SetAutocenter(value uint16) error {
	if _, err := xinputDeviceFor(d); err != nil {
		return err
	}
	return ErrNotImplemented
}

// Rumble uploads and plays a rumble effect once.
func (d *Device) Rumble(strong, weak uint16, length time.Duration) (int16, error) {
	id, err := d.UploadRumble(NewRumbleEffect(strong, weak, length))
	if err != nil {
		return 0, err
	}
	if err := d.PlayEffect(id, 1); err != nil {
		return 0, err
	}
	return id, nil
}

func (d *xinputDevice) playEffect(id int16, repeat int32) error {
	if repeat == 0 {
		return d.stopVibration()
	}

	d.mu.Lock()
	effect, ok := d.effects[id]
	if !ok {
		d.mu.Unlock()
		return ErrNotFound
	}
	if repeat > 1 && effect.Length > 0 {
		effect.Length *= time.Duration(repeat)
	}
	d.rumbleGeneration++
	generation := d.rumbleGeneration
	d.mu.Unlock()

	if effect.Delay > 0 {
		go d.startVibrationAfter(effect, generation)
		return nil
	}
	return d.startVibration(effect, generation)
}

func (d *xinputDevice) stopVibration() error {
	d.mu.Lock()
	d.rumbleGeneration++
	d.mu.Unlock()

	if err := xinputSetVibration(d.index, 0, 0); err != nil {
		if isXInputNotConnected(err) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

func (d *xinputDevice) startVibrationAfter(effect RumbleEffect, generation uint64) {
	timer := time.NewTimer(effect.Delay)
	defer timer.Stop()
	<-timer.C

	d.mu.Lock()
	stale := generation != d.rumbleGeneration
	d.mu.Unlock()
	if stale {
		return
	}
	_ = d.startVibration(effect, generation)
}

func (d *xinputDevice) startVibration(effect RumbleEffect, generation uint64) error {
	if err := xinputSetVibration(d.index, effect.Strong, effect.Weak); err != nil {
		if isXInputNotConnected(err) {
			return ErrNotFound
		}
		return err
	}

	if effect.Length > 0 {
		go d.stopVibrationAfter(effect.Length, generation)
	}
	return nil
}

func (d *xinputDevice) stopVibrationAfter(length time.Duration, generation uint64) {
	timer := time.NewTimer(length)
	defer timer.Stop()
	<-timer.C

	d.mu.Lock()
	stale := generation != d.rumbleGeneration
	d.mu.Unlock()
	if stale {
		return
	}
	_ = d.stopVibration()
}
