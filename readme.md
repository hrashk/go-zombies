A zombies game that runs in an ascii terminal.
It demonstrates collision detection, game loop, and objects.

To run the game
```sh
go run .
```

To build the binary
```sh
go build
```

You need to run the binary in order to debug because the tcell library needs an action terminal.
To allow attaching vscode debugger to the running process, run the following command:
```bash
echo 0 | sudo tee /proc/sys/kernel/yama/ptrace_scope
```

Also, add the following configuration to .vscode/launch.json
```json
{
    "name": "Attach to Process",
    "type": "go",
    "request": "attach",
    "mode": "local",
    "processId": 0
}
```
