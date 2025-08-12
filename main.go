package main

import (
    "fmt"
    "time"

    rl "github.com/gen2brain/raylib-go/raylib"
)

type Block struct {
    Index     int
    Timestamp string
    Data      string
    PrevHash  string
    Hash      string
    Nonce     int
}

func createBlock() Block {
    return Block{
        Index:     1,
        Timestamp: time.Now().Format("2006-01-02 15:04:05"),
        Data:      "Questo è il primo blocco",
        PrevHash:  "0000000000000000",
        Hash:      "abcd1234ef567890",
        Nonce:     12345,
    }
}

func main() {
    rl.InitWindow(800, 400, "Visualizza Blocco Blockchain")
    rl.SetTargetFPS(60)

    block := createBlock()

    for !rl.WindowShouldClose() {
        rl.BeginDrawing()
        rl.ClearBackground(rl.RayWhite)

        rl.DrawText(fmt.Sprintf("Index: %d", block.Index), 20, 20, 20, rl.Black)
        rl.DrawText(fmt.Sprintf("Timestamp: %s", block.Timestamp), 20, 50, 20, rl.Black)
        rl.DrawText(fmt.Sprintf("Data: %s", block.Data), 20, 80, 20, rl.Black)
        rl.DrawText(fmt.Sprintf("PrevHash: %s", block.PrevHash), 20, 110, 20, rl.Black)
        rl.DrawText(fmt.Sprintf("Hash: %s", block.Hash), 20, 140, 20, rl.Black)
        rl.DrawText(fmt.Sprintf("Nonce: %d", block.Nonce), 20, 170, 20, rl.Black)

        rl.EndDrawing()
    }

    rl.CloseWindow()
}
