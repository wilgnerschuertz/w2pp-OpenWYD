# OpenWYD Portal

Frontend Vue 3 + Vite + Pinia para o servidor OpenWYD. O navegador fala somente
com o BFF HTTP local; o BFF traduz as chamadas para o `webserver` gRPC.

## Desenvolvimento

Com a stack Docker do repositório ativa:

```bash
cd frontend
npm install
npm run dev:api
# em outro terminal
npm run dev
```

Abra `http://localhost:5173`. O BFF escuta apenas em `127.0.0.1:8787` e usa
`127.0.0.1:7600` como endereço padrão do `webserver` gRPC.

O BFF conserva a sessão em memória por cookie `httpOnly`; ele é voltado ao
desenvolvimento local. Em produção, use TLS/mTLS entre BFF e webserver, um
armazenamento de sessão compartilhado e uma identidade autenticada que não
aceite `account_id` ou `moderator_id` vindo do navegador.

## Container

Com a stack principal ativa, execute na raiz do repositório:

```bash
docker compose up -d --build frontend
```

O portal ficará disponível em `http://localhost:5173`. O container usa a rede
interna do compose para falar com `webserver:7600` e `tmserver`.
