# Audio Prompts examples

Run one method from the repository root with `go run ./examples/teams_admin_api/audio_prompts/<Method>`. Authentication comes from the ignored `examples/config.local.json`. Replace the IDs and values in the selected file with your test resources. Each example calls one remote SDK method.

Full replacement updates send the settings shown in the example; include every existing setting you intend to keep.

Create reads `examples/greeting.wav`; supply your own audio file. Download examples print the byte count.

- [List](List/main.go)
- [GetById](GetById/main.go)
- [GetContentById](GetContentById/main.go)
- [DeleteById](DeleteById/main.go)
- [Create](Create/main.go)
