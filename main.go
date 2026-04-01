// ファイル: main.go
// 説明: GreetServiceのサーバー実装

package main

import (
  "context"
  "fmt"
  "log"
  "net/http"

  "connectrpc.com/connect"
  "github.com/rs/cors"
  "golang.org/x/net/http2"
  "golang.org/x/net/http2/h2c"

greetv1proto "github.com/shugo1125/greet-proto/gen/go/proto"
greetv1connect "github.com/shugo1125/greet-proto/gen/go/proto/protoconnect"
)

// GreetServer構造体：挨拶サービスの実装
type GreetServer struct{}

// Greet関数：挨拶リクエストを受け取り、挨拶レスポンスを返す
func (s *GreetServer) Greet(
  ctx context.Context,
  req *connect.Request[greetv1proto.GreetRequest],
) (*connect.Response[greetv1proto.GreetResponse], error) {
  // リクエストのヘッダーをログに記録
  log.Println("リクエストヘッダー: ", req.Header())

  // 挨拶メッセージを作成
  res := connect.NewResponse(&greetv1proto.GreetResponse{
    Greeting: fmt.Sprintf("こんにちは、%sさん！", req.Msg.Name),
  })

  // レスポンスにカスタムヘッダーを設定
  res.Header().Set("Greet-Version", "v1")

  return res, nil
}

func main() {
  // GreetServerのインスタンスを作成
  greeter := &GreetServer{}

  // 新しいServeMux（HTTPリクエストのルーティング）を作成
  mux := http.NewServeMux()

  // GreetServiceハンドラーを作成し、パスとハンドラーを取得
  path, handler := greetv1connect.NewGreetServiceHandler(greeter)

  // パスとハンドラーをmuxに登録
  mux.Handle(path, handler)

  // CORSミドルウェアを作成
  corsHandler := cors.New(cors.Options{
    AllowedOrigins: []string{"http://localhost:5173"}, // Viteのデフォルトポート
    AllowedMethods: []string{"GET", "POST", "OPTIONS"},
    AllowedHeaders: []string{"Content-Type", "Connect-Protocol-Version", "Connect-Timeout-Ms", "Greet-Version"},
    ExposedHeaders: []string{"Greet-Version"},
  })

  // サーバーを起動
  log.Println("サーバーを開始します: http://localhost:8080")
  http.ListenAndServe(
    "localhost:8080",
    corsHandler.Handler(h2c.NewHandler(mux, &http2.Server{})),
  )
}
