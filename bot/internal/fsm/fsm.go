package fsm

import (
	"bot/internal/models"
	"fmt"
)

type Contact struct {
	Phone string
}
type Event struct {
	Text    string
	PhotoID string
	DocID   string
	Contact *Contact
}
type fsm struct {
	initialStateKey string
	dialog          map[string]StateStruct
	commandsMap     map[string]func() (*StateStruct, error)
}

func (f *fsm) SetInitState(stateKey string) error {
	if _, ok := f.dialog[stateKey]; !ok {
		return fmt.Errorf("SetInitState; state %s not found", stateKey)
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

func (f *fsm) AddState(stateKey string, messageFunc func(user *models.User, msgr Messenger) Message, callbackText func(user *models.User, msgr Messenger, pushedButton string) (string, error)) {
	f.dialog[stateKey] = StateStruct{
		GetMessage:   messageFunc,
		CallbackText: callbackText,
		CallbackPic:  nil,
	}
}

func (f *fsm) SetTextCallback(stateKey string, callbackText func(user *models.User, msgr Messenger, pushedButton string) (string, error)) error {
	state, ok := f.dialog[stateKey]
	if !ok {
		return fmt.Errorf("SetTextCallback; state %s not found", stateKey)
	}
	state.CallbackText = callbackText
	f.dialog[stateKey] = state
	return nil
}

func (f *fsm) SetPhotoCallback(stateKey string, callbackPic func(user *models.User, msgr Messenger, fileID string) (string, error)) error {
	state, ok := f.dialog[stateKey]
	if !ok {
		return fmt.Errorf("SetPhotoCallback; state %s not found", stateKey)
	}
	state.CallbackPic = callbackPic
	f.dialog[stateKey] = state
	return nil
}

func (f *fsm) SetContactCallback(stateKey string, callback func(user *models.User, msgr Messenger, contact Contact) (string, error)) error {
	state, ok := f.dialog[stateKey]
	if !ok {
		return fmt.Errorf("SetContactCallback; state %s not found", stateKey)
	}
	state.CallbackContact = callback
	f.dialog[stateKey] = state
	return nil
}

func (f *fsm) SetDocCallback(stateKey string, callback func(user *models.User, msgr Messenger, docID string) (string, error)) error {
	state, ok := f.dialog[stateKey]
	if !ok {
		return fmt.Errorf("SetDocCallback; state %s not found", stateKey)
	}
	state.CallbackDoc = callback
	f.dialog[stateKey] = state
	return nil
}

func (f *fsm) Process(user *models.User, msgr Messenger, stateKey string, event Event) (*ProcessResult, error) {

	if stateKey == "" {
		stateKey = f.initialStateKey
		m := f.dialog[stateKey].GetMessage(user, msgr)
		return &ProcessResult{
			Message:   m,
			NextState: stateKey,
		}, nil
	}
	stateStruct, ok := f.dialog[stateKey]
	if !ok {
		return nil, fmt.Errorf("Process; state %s not found", stateKey)
	}
	nextStateKey := stateKey
	var err error
	if event.Text != "" && stateStruct.CallbackText != nil {
		nextStateKey, err = stateStruct.CallbackText(user, msgr, event.Text)
		if err != nil {
			return nil, fmt.Errorf("callback for state %s failed", stateKey)
		}
		if nextStateKey == "" {
			nextStateKey = stateKey
		}
	} else if event.PhotoID != "" && stateStruct.CallbackPic != nil {
		nextStateKey, err = stateStruct.CallbackPic(user, msgr, event.PhotoID)
		if err != nil {
			return nil, fmt.Errorf("callback for state %s failed", stateKey)
		}
	} else if event.Contact != nil && stateStruct.CallbackContact != nil {
		nextStateKey, err = stateStruct.CallbackContact(user, msgr, *event.Contact)
		if err != nil {
			return nil, fmt.Errorf("callback for state %s failed", stateKey)
		}
	} else if event.DocID != "" && stateStruct.CallbackDoc != nil {
		nextStateKey, err = stateStruct.CallbackDoc(user, msgr, event.DocID)
		if err != nil {
			return nil, fmt.Errorf("callback for state %s failed", stateKey)
		}
	}

	nextStateStruct, ok := f.dialog[nextStateKey]
	if !ok {
		return nil, fmt.Errorf(`Process; state "%s" not found`, nextStateKey)
	}

	return &ProcessResult{
		Message:   nextStateStruct.GetMessage(user, msgr),
		NextState: nextStateKey,
	}, nil
}

func (f *fsm) Get() map[string]StateStruct {
	return f.dialog
}

func (f *fsm) Merge(m map[string]StateStruct) {
	for k, v := range m {
		f.dialog[k] = v
	}
}
