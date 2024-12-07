package fsm

// type Action struct {
// }

// func (a *Action) Action1(event string) (string, error) {
// 	fmt.Println("Action1")
// 	if event == "Hi" {
// 		return "second", nil
// 	} else if event == "Bye" {
// 		return "third", nil
// 	}
// 	return "", nil
// }

// func (a *Action) Action2(event string) (string, error) {
// 	if event == "Hello" {
// 		return "initial", nil
// 	} else if event == "Bye" {
// 		return "third", nil
// 	}
// 	return "", nil
// }

// func TestNewFSM(t *testing.T) {
// 	actions := &Action{}
// 	f := NewFSM()
// 	if f == nil {
// 		t.Error("NewFSM() returned nil")
// 	}
// 	f.AddDialog("initial",
// 		[]string{"Let's get to know each other first! Please state your full name, for example, Pedro Leone."},
// 		[]string{"Hi", "Bye"},
// 		actions.Action1)

// 	f.AddDialog("second",
// 		[]string{`Please enter your phone number (e.g. +51987654321):`,
// 			`⚠️ Make sure the phone number is in the format: +51 and nine consecutive digits, as in the example.`,
// 			`💳 Please note that the phone number must be linked to a bank account, as we will transfer the money there.`},
// 		[]string{"Hello", "Bye"},
// 		actions.Action2)

// 	f.SetState("initial")
// 	state := f.GetCurrentState()
// 	require.Len(t, state.GetText(), 1)
// 	require.Equal(t, "Let's get to know each other first! Please state your full name, for example, Pedro Leone.", state.GetText()[0])
// 	state, err := f.ProcessText("Hi")
// 	require.NoError(t, err)
// 	require.Len(t, state.GetText(), 3)
// 	require.Equal(t, "Please enter your phone number (e.g. +51987654321):", state.GetText()[0])
// 	require.Equal(t, `⚠️ Make sure the phone number is in the format: +51 and nine consecutive digits, as in the example.`, state.GetText()[1])
// 	require.Equal(t, `💳 Please note that the phone number must be linked to a bank account, as we will transfer the money there.`, state.GetText()[2])

// }
