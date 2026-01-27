## Cross Build For Window

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc CGO_CFLAGS="-I$HOME/raylib/" CGO_LDFLAGS="-L$HOME/raylib -lraylib -lopengl32 -lgdi32 -lwinmm"
```
