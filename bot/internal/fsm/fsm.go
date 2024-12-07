package fsm

import (
	"bot/internal/models"
	"fmt"
)

type Event struct {
	Text string
	Pic  string
}
type fsm struct {
	initialStateKey string
	dialog          map[string]StateStruct
	commandsMap     map[string]func() (*StateStruct, error)
}

func (f *fsm) SetInitState(stateKey string) error {
	if _, ok := f.dialog[stateKey]; !ok {
		return fmt.Errorf("state %s not found", stateKey)
	}
	f.initialStateKey = stateKey
	return nil
}

func NewFSM() *fsm {
	return &fsm{
		dialog:      make(map[string]StateStruct),
		commandsMap: map[string]func() (*StateStruct, error){},
	}
}

func (f *fsm) AddState(stateKey string, text []string, buttons []string, callbackText func(user *models.User, pushedButton string) (string, error)) {
	f.dialog[stateKey] = StateStruct{
		Text:         text,
		ButtonList:   buttons,
		CallbackText: callbackText,
		CallbackPic:  nil,
	}
}

func (f *fsm) SetTextCallback(stateKey string, callbackText func(user *models.User, pushedButton string) (string, error)) error {
	state, ok := f.dialog[stateKey]
	if !ok {
		return fmt.Errorf("state %s not found", stateKey)
	}
	state.CallbackText = callbackText
	f.dialog[stateKey] = state
	return nil
}

func (f *fsm) SetPhotoCallback(stateKey string, callbackPic func(user *models.User, fileLink string) (string, error)) error {
	state, ok := f.dialog[stateKey]
	if !ok {
		return fmt.Errorf("state %s not found", stateKey)
	}
	state.CallbackPic = callbackPic
	f.dialog[stateKey] = state
	return nil
}

func (f *fsm) Process(user *models.User, stateKey string, event Event) (*ProcessResult, error) {

	if stateKey == "" {
		stateKey = f.initialStateKey
		return &ProcessResult{
			StateStruct: f.dialog[stateKey],
			NextState:   stateKey,
		}, nil
	}
	stateStruct, ok := f.dialog[stateKey]
	if !ok {
		return nil, fmt.Errorf("state %s not found", stateKey)
	}
	nextStateKey := stateKey
	var err error
	if event.Text != "" && stateStruct.CallbackText != nil {
		nextStateKey, err = stateStruct.CallbackText(user, event.Text)
		if err != nil {
			return nil, fmt.Errorf("callback for state %s failed", stateKey)
		}
		if nextStateKey == "" {
			nextStateKey = stateKey
		}
	} else if event.Pic != "" && stateStruct.CallbackPic != nil {
		nextStateKey, err = stateStruct.CallbackPic(user, event.Pic)
		if err != nil {
			return nil, fmt.Errorf("callback for state %s failed", stateKey)
		}
	}

	nextStateStruct, ok := f.dialog[nextStateKey]
	if !ok {
		return nil, fmt.Errorf(`state "%s" not found`, nextStateKey)
	}
	return &ProcessResult{
		StateStruct: nextStateStruct,
		NextState:   nextStateKey,
	}, nil
}
