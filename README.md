# grpc-go-nestjs

Integração **poliglota via gRPC**: um **servidor Go** (serviço de precificação)
conversando com um **gateway NestJS** que expõe a operação como REST. Mostra
como serviços em linguagens diferentes se comunicam num sistema distribuído,
com contrato forte (Protocol Buffers) em vez de JSON solto.

```
  cliente HTTP ──REST──▶  gateway NestJS  ──gRPC (protobuf)──▶  servidor Go
                          (Node/TypeScript)                     (pricing)
```

## Destaques

- **Contrato-primeiro** — a API é definida em [`proto/pricing.proto`](proto/pricing.proto);
  os stubs de Go são gerados a partir dele.
- **gRPC de verdade** — o gateway abre um canal gRPC para o servidor Go; os
  **códigos de status** gRPC (`NotFound`, `InvalidArgument`) são traduzidos para
  HTTP (404, 400) no gateway.
- **Camadas dos dois lados** — no Go, a regra de precificação é pura (sem gRPC);
  no Nest, o cliente gRPC fica atrás de um *port*, então o controller é testável
  sem rede.
- **Cobertura 100%** — servidor Go e gateway NestJS, cada um com seu gate na CI.

## Domínio

Um serviço de **cotação de preço**: dado um produto, quantidade e um cupom
opcional, calcula subtotal, desconto e total (em centavos). Cupons: `SAVE10`
(10%) e `SAVE20` (20%).

## Estrutura (monorepo)

```
proto/pricing.proto        # contrato gRPC (fonte da verdade)
go-server/                 # servidor gRPC em Go
├── internal/pricing/      #   regra de precificação (pura)
├── internal/grpcserver/   #   handler gRPC -> dominio
├── gen/pricingv1/         #   stubs gerados pelo protoc (versionados)
└── cmd/server/            #   bootstrap
node-gateway/              # gateway NestJS (REST -> gRPC)
├── src/pricing/           #   controller + client (port) + adapter gRPC
└── src/app.controller.ts  #   health
```

## Como rodar

### Docker (os dois serviços juntos)

```bash
docker compose up --build
# gateway em http://localhost:3000
```

### Local

```bash
# 1) servidor Go
cd go-server && go run ./cmd/server        # gRPC em :50051

# 2) gateway NestJS (noutro terminal)
cd node-gateway && npm install && npm run build
GO_SERVER_ADDR=localhost:50051 node dist/main.js   # http://localhost:3000
```

## Uso

```bash
curl "http://localhost:3000/quote?productId=teclado&quantity=2&coupon=SAVE10"
# -> {"productId":"teclado","quantity":2,"unitPriceCents":12990,
#     "subtotalCents":25980,"discountCents":2598,"totalCents":23382}

curl -i "http://localhost:3000/quote?productId=inexistente&quantity=1"   # 404
curl -i "http://localhost:3000/quote?productId=teclado&quantity=0"       # 400
```

| Método | Rota      | Descrição                          |
| ------ | --------- | ---------------------------------- |
| GET    | `/quote`  | Cotação (`productId`, `quantity`, `coupon?`) — via gRPC |
| GET    | `/health` | Health check do gateway            |

## Testes e cobertura

```bash
# servidor Go
cd go-server && go test ./internal/... -cover

# gateway NestJS
cd node-gateway && npm run test:cov
```

Ambos são exigidos em **100%**. Os stubs gerados, o bootstrap e o adapter gRPC
concreto (validado pelo `docker compose`) ficam fora da métrica unitária.

## Regenerar os stubs (ao mudar o `.proto`)

```bash
cd go-server
protoc -I ../proto \
  --go_out=. --go_opt=module=github.com/eriksonwilliam/grpc-go-nestjs/go-server \
  --go-grpc_out=. --go-grpc_opt=module=github.com/eriksonwilliam/grpc-go-nestjs/go-server \
  ../proto/pricing.proto
```

## Licença

MIT.
