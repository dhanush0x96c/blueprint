# VHS demo tape for Blueprint CLI
# Run: vhs examples/demo/demo.tape

Output examples/demo/demo.gif

Set Shell bash
Set FontSize 22
Set Width 1200
Set Height 780
Set Padding 30
Set Theme "Catppuccin Mocha"
Set TypingSpeed 60ms
Set PlaybackSpeed 1

Hide
Type 'just install && gobin="$(go env GOBIN)" && export PATH="${gobin:-$(go env GOPATH)/bin}:$PATH"'
Enter
Sleep 5s
Type "alias cat='bat --paging=never' tree='eza --tree'"
Enter
Type "cd $(mktemp -d) && clear"
Enter
Sleep 1s
Show

Sleep 500ms
Type "bp init go-cli"
Sleep 500ms
Enter
Sleep 2s

Space
Sleep 1.5s
Enter
Sleep 1.5s

Type "wild-idea"
Sleep 500ms

Tab
Sleep 500ms

Type "github.com/example/wild-idea"
Sleep 500ms

Tab
Sleep 500ms

Ctrl+U
Backspace
Type "A wild idea brought to life"
Sleep 1s
Enter
Sleep 1s

Left
Sleep 1s
Enter
Sleep 3s

Type "clear"
Sleep 500ms
Enter
Sleep 500ms

Type "tree wild-idea"
Sleep 500ms
Enter
Sleep 3s

Type "cat wild-idea/main.go"
Sleep 500ms
Enter
Sleep 5s

