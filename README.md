# Lab1 Cloud - Sistema CEP-Clima

Sistema em Go que recebe um CEP, identifica a cidade correspondente via ViaCEP e retorna o clima atual (temperatura em Celsius, Fahrenheit e Kelvin) via WeatherAPI.

## URL em Produção (Cloud Run)

> https://lab-1-cloud-843334066206.us-central1.run.app

## API

### Endpoint

```
GET /{cep}
```

### Cenários de Resposta

| Cenário | Código | Exemplo |
|---------|--------|---------|
| Sucesso | 200 | `{"temp_C": 28.5, "temp_F": 83.3, "temp_K": 301.5}` |
| CEP inválido (formato) | 422 | `"invalid zipcode"` |
| CEP não encontrado | 404 | `"can not find zipcode"` |

### Exemplos

```bash
# Sucesso
curl https://lab-1-cloud-843334066206.us-central1.run.app/01310100

# CEP inválido
curl https://lab-1-cloud-843334066206.us-central1.run.appp/123

# CEP não encontrado
curl https://lab-1-cloud-843334066206.us-central1.run.app/99999999
```

## Rodando Localmente

### Pré-requisitos

- Go 1.24+
- Chave da [WeatherAPI](https://www.weatherapi.com/signup.aspx) (gratuita)

### Via Go

Com um arquivo `.env` na raiz do projeto (veja `.env.example`), basta:

```bash
go run ./cmd/server
```

Ou defina a variável manualmente: `export WEATHER_API_KEY=sua-chave-aqui`

O servidor sobe em `http://localhost:8080`.

### Via Docker

```bash
docker build -t lab1-cloud .
docker run -p 8080:8080 --env-file .env lab1-cloud
```

O `--env-file .env` lê as variáveis do seu `.env` local, sem precisar passá-las manualmente.

Teste:

```bash
curl http://localhost:8080/01310100
```

## Testes

```bash
go test ./...
```
