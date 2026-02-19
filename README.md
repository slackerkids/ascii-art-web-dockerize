# Ascii Art

Tool for generating **ASCII** text from user input written in Go

Standard packages used only.

Make sure your Go version is **1.25.5** or above

## Program start:

1. Clone project: `git clone https://01.tomorrow-school.ai/git/bsagidan/ascii-art-web-dockerize.git`
2. Open directory: `cd ascii-art-web-dockerize`
3. Start with Docker: `make start` (Build the container and run)
4. Cleanup: `make clean` (Stop's the container and remove)
5. Start without Docker: `go run cmd/server/main.go` or `make app-run`

If something doesn't work contact **Telegram**: **_@slackerkid_**

## Project structure:

1. **cmd/server** - main.go file
2. **internal/**
   - **handler** - application handlers
   - **service** - ascii service
3. **assets** - provided ascii files
4. **web** - web files (static, html, css...)
5. **Makefile** - commands for running the app
6. **Dockerfile**

---

Made by Bakhtiyar.S
