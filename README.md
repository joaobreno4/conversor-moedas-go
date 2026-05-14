# Conversor de Moedas BRL (CLI)

Uma ferramenta de linha de comando robusta escrita em **Go** para converter valores de Reais (BRL) para diversas moedas estrangeiras. O projeto utiliza dados externos via JSON, empacotamento com Docker e validação automatizada via GitHub Actions.

## Funcionalidades

- **Conversão Instantânea**: Transforma BRL em USD, EUR, JPY, GBP, CHF e AUD.
- **Configuração Externa**: As taxas de câmbio são lidas de um arquivo `rates.json`, permitindo atualizações sem recompilação.
- **Interface Amigável**: Ajuda dinâmica que lista as moedas suportadas caso os argumentos estejam incorretos.
- **Pronto para DevOps**: Inclui Dockerfile multi-stage e Pipeline de CI (GitHub Actions).

## ecnologias e Conceitos

- **Linguagem**: [Go (Golang)](https://go.dev/)
- **Containerização**: Docker (Multi-stage build para imagens leves)
- **CI/CD**: GitHub Actions (Build e Testes de integração automatizados)
- **Dados**: Persistência e leitura de arquivos JSON

## Como Instalar e Rodar

### Execução Local (Go instalado)
1. Clone o repositório:
   ```bash
   git clone [https://github.com/seu-usuario/conversor-moedas-go.git](https://github.com/seu-usuario/conversor-moedas-go.git)
   cd conversor-moedas-go
Compile o binário:

Bash
go build -o convert main.go
Execute:

Bash
./convert 100 USD


### Execução via Docker
Se você não tem Go instalado, pode usar o container:
```bash
docker build -t conversor-go .
docker run --rm conversor-go 50 EUR
 Integração Contínua (CI)
O projeto conta com um workflow no GitHub Actions que:

Valida a sintaxe do código Go.

Realiza o build do binário.

Constrói a imagem Docker.

Executa um teste de integração garantindo que a saída do container está correta.

📄 Licença
Este projeto foi desenvolvido para fins de estudo e prática de fundamentos de Backend e Infraestrutura.


---

Criado por João Breno pra portfólio de infraestrutura e DevOps
