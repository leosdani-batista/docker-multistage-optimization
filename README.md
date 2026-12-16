# Docker Multi-stage Build — Otimização de Imagens


## Execução rápida via Docker Hub

Para experimentar a aplicação, não é necessário instalar Go, clonar o repositório ou construir uma imagem Docker.

Com o Docker instalado e em execução, abra um terminal e execute:

```bash
docker run --rm -it leosdanys/scratch-go:1.0
```

O Docker baixará automaticamente a imagem caso ela ainda não esteja disponível localmente.

Digite seu primeiro nome quando solicitado.

**Exemplo de saída:**

```text
Qual é seu nome: Leosdani
Oi, Leosdani! Eu sou a linguagem Go!
```

A imagem foi construída utilizando Multi-stage Build, compilação estática em Go e Scratch, resultando em apenas 2,37 MB de espaço em disco no ambiente de testes.

**Imagem no Docker Hub:**

https://hub.docker.com/r/leosdanys/scratch-go

Para estudar o processo de construção e reproduzir a otimização, siga as instruções de compilação disponíveis nas próximas seções deste README.

## Sobre o projeto

Laboratório desenvolvido durante o Bootcamp Jornada DevOps com AWS - Impulso, da DIO, com o objetivo de construir, executar e otimizar imagens Docker utilizando Multi-stage Build e a linguagem Go.

O projeto compara duas estratégias de construção de imagens: Alpine Linux e Scratch.

## Tecnologias utilizadas

- Docker
- Dockerfile
- Golang
- Alpine Linux
- Scratch
- Ubuntu Server
- Git e GitHub

## Estrutura do projeto

```text
docker-multistage-optimization/
├── app.go
├── Dockerfile.alpine
├── Dockerfile.scratch
├── .dockerignore
└── README.md
```

## Arquitetura

A construção é dividida em duas etapas:

1. Compilação da aplicação utilizando a imagem oficial do Golang.
2. Transferência do binário compilado para uma imagem de execução mínima.

Essa abordagem evita a inclusão do compilador e das ferramentas de desenvolvimento na imagem final.

## Construção das imagens

### Alpine

```bash
docker build -f Dockerfile.alpine -t alpine-go:1.0 .
```

### Scratch

```bash
docker build -f Dockerfile.scratch -t scratch-go:1.0 .
```

## Execução

```bash
docker run --rm -it alpine-go:1.0
```

```bash
docker run --rm -it scratch-go:1.0
```

Exemplo de saída:

```text
Qual é seu nome: Leo
Oi, Leo! Eu sou a linguagem Go!
```

## Resultados obtidos

Os resultados abaixo foram coletados durante a execução do laboratório em Ubuntu Server.

| Métrica | Alpine | Scratch |
|---|---:|---:|
| Disk Usage | 17 MB | 2,37 MB |
| Content Size | 5,41 MB | 749 kB |
| Tempo de build | 7,1 s | 5,6 s |
| Shell disponível | Sim | Não |
| Compilador na imagem final | Não | Não |
| Teste de execução | Sucesso | Sucesso |

### Redução do tamanho da imagem

A utilização de Scratch, combinada com a otimização do binário Go, proporcionou uma redução de aproximadamente 86,06% no espaço em disco em relação à versão Alpine.

## Análise das imagens

```bash
docker images
docker history alpine-go:1.0
docker history scratch-go:1.0
```

## Técnicas de otimização

- Multi-stage Build.
- Compilação com CGO_ENABLED=0.
- Remoção de símbolos e informações de depuração com ldflags.
- Transferência exclusiva do binário executável.
- Utilização de imagens mínimas.
- Controle do contexto de construção com .dockerignore.

## Limitações

A imagem Scratch não possui shell, gerenciador de pacotes ou ferramentas tradicionais de diagnóstico.

As imagens base utilizam a tag latest, portanto os resultados podem variar em futuras construções.

Os tempos de construção dependem do hardware, da conexão de rede e do cache disponível.

## Conceitos praticados

- Containerização.
- Otimização de imagens Docker.
- Compilação de aplicações Go.
- Separação entre ambientes de build e runtime.
- Gerenciamento de camadas.
- Infraestrutura imutável.
- Controle de versão.

## Autor

Leosdani Batista

https://github.com/leosdani-batista
