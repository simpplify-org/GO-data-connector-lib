> **Status: ativo — faz parte do ecossistema do Orbeo**
>
> Biblioteca Go (`github.com/simpplify-org/GO-data-connector-lib`) importada pelos microsserviços; não tem contêiner nem deploy. A maior parte dos serviços que a importam é do **Orbeo**; a Simpplify está migrando o resto para o monólito (`simpp-monolito`), então hoje ela só recebe o que o Orbeo precisa. Última mudança: `firstaccessinvite` (envio do convite de primeiro acesso por SES), PR #24 de 18/11/2026. Revisado em 02/12/2026.
>
> - **Por que está ativa:** os `go.mod` de `simpplify-org` (lidos em 02/12/2026) mostram **7 serviços ativos** que a importam: `GO-fidc-service`, `GO-contact-service`, `GO-auth-service`, `GO-signflow-service`, `GO-bdr-webhook` (todos essenciais do Orbeo, em operação), `GO-user-first-access-service` e `GO-crm-service` (CRM Nexum, em produção). Os outros importadores são descontinuados ou vão ser excluídos (`GO-simpplify`, `GO-user-service`, `GO-anticipation-hub-service`, `GO-eam-service`, `GO-email-service`, `GO-imap-service`, `GO-lms-service`, `GO-nfe-validator-service`, `GO-provider-to-user-service`).
> - **O repositório precisa continuar público e intacto:** os serviços fixam a lib por commit (pseudo-versão), e o `go build` baixa o código daqui. Excluir, tornar privado ou reescrever a `main` quebra o build deles. Mescle sem squash.
> - **Quando poderá ser descontinuada (só depois de tudo isso):** quando `fidc`, `contact`, `auth`, `signflow`, `bdr-webhook`, `user-first-access` e `crm` deixarem de importá-la (ou forem para o monólito). Rever esta lista antes.
> - **Pacotes:** `queue` (SQS), `conn` (conexão com bancos), `call` (HTTP), `bucket` (S3), `email` (SendGrid/SMTP), `firstaccessinvite` (SES com fallback), `whatsapp` (Twilio), `slack` (relatório de erros) e `tracer` (OpenTelemetry por gRPC). Os quatro últimos ainda não têm seção própria neste README.
> - **Em aberto:** 0 issues; 8 branches além da `main`, a conferir (algumas parecem já mescladas).

# Documentação GO-data-connector-lib

## Descrição Geral
Esta biblioteca escrita em Go foi projetada para simplificar tarefas comuns em projetos, incluindo:

- **Integração com Amazon SQS**: Envio de mensagens e Consumo para filas SQS com suporte a deduplicidade e configurações personalizadas.
- **Gerenciamento de conexão com bancos de dados**: Criação de conexões com diversos tipos de bancos de dados usando um formato de configuração padronizado.
- **Facilitação de Requisições HTTP**: Execução de requisições HTTP de forma simples e padronizada.
- **Consumo e publicacao de itens no BucketS3 da AWS** : Faz Upload e Baixa arquivos, Cria/Deleta Bucket.

---

## Funcionalidades

### 1. Enviar Mensagens para Amazon SQS

O pacote `queue` facilita o envio de mensagens para filas SQS da AWS. Ele gerencia configurações, autenticação e cria mensagens com duplicidade automática, garantindo consistência no envio de dados.

#### Inicialização do Cliente SQS

Para usar a funcionalidade de envio de mensagens, crie uma instância da estrutura `ToSqs`:

```go
import "github.com/simpplify-org/GO-data-connector-lib/queue"

sqsClient := queue.NewToSqs(
    "AWS_ACCESS_KEY",
    "AWS_SECRET_KEY",
    "AWS_REGION",
    "QUEUE_URL",
)
```

**Parâmetros:**
- `AWS_ACCESS_KEY`: Chave de acesso da AWS.
- `AWS_SECRET_KEY`: Chave secreta da AWS.
- `AWS_REGION`: Região onde a fila está hospedada.
- `QUEUE_URL`: URL da fila SQS.

#### Envio de Mensagens

Use o método `SendMessage` para enviar mensagens para a fila:

```go
message := []byte("Sua mensagem aqui")
messageGroupId := "grupo-de-mensagens"

result, err := sqsClient.SendMessage(message, messageGroupId)
if err != nil {
    log.Fatalf("Erro ao enviar mensagem: %v", err)
}

log.Printf("Mensagem enviada com sucesso: %v", result)
```

**Como funciona:**
- A mensagem precisa ser em bytes.
- É gerado um ID random para evitar duplicidade nas mensagens.
- O método retorna a resposta da AWS com detalhes sobre o envio.


#### Consumir Mensagens
   O pacote queue também oferece uma forma de consumir mensagens de maneira genérica, retornando um canal (chan) de mensagens que podem ser processadas em goroutines, permitindo integração simples com o seu fluxo de dados.
   Inicialização do Consumer

```go
  cfgConsumer := queue.ConsumerConfig{
  MaxNumberOfMessages: 10,          // Quantas mensagens buscar por vez
  WaitTimeSeconds:     10,          // Long polling
  VisibilityTimeout:   30,          // Timeout de invisibilidade
  PollInterval:        1 * time.Second, // Intervalo entre polls
  BufferSize:          50,          // Tamanho do buffer do canal
  }
  
  msgCh, err := sqsClient.Consume(context.Background(), cfgConsumer)
  if err != nil {
  log.Fatalf("Erro ao iniciar consumer: %v", err)
  }
```

#### Processamento de Mensagens
```go
for msg := range msgCh {
    log.Printf("Mensagem recebida: %s", *msg.Body)
    // Depois de processar, você pode deletar a mensagem
    err := sqsClient.DeleteMessage(msg)
    if err != nil {
        log.Printf("Erro ao deletar mensagem: %v", err)
    }
}
```
**Como funciona:**
- O consumer usa long polling para reduzir chamadas desnecessárias à AWS.
- As mensagens são entregues pelo canal (chan) para processamento concorrente.
- Cada mensagem pode ser deletada após processamento usando DeleteMessage.
---

### 2. Gerenciar Conexão com Bancos de Dados

O pacote `conn` facilita a configuração e criação de conexões com bancos de dados compatíveis com o pacote `database/sql`.

#### Configuração da Conexão

Crie uma configuração utilizando a estrutura `Config`:

```go
import "github.com/simpplify-org/GO-data-connector-lib/conn"

dbConfig := conn.Config{
    DBDriver:   "postgres", // Ou "mysql", "sqlite", etc.
    DBUser:     "usuario",
    DBPassword: "senha",
    DBHost:     "localhost",
    DBPort:     "5432",
    DBDatabase: "meu_banco",
    DBSSLMode:  "?sslmode=disable", // Opcional, para Postgres
}
```

**Parâmetros:**
- `DBDriver`: Driver do banco (ex.: `postgres`, `mysql`).
- `DBUser`: Usuário para autenticação no banco.
- `DBPassword`: Senha do usuário.
- `DBHost`: Endereço do servidor do banco.
- `DBPort`: Porta para conexão.
- `DBDatabase`: Nome do banco de dados.
- `DBSSLMode`: Parâmetros adicionais de configuração SSL (ex.: `?sslmode=disable`).

#### Criação da Conexão

Use a função `NewConn` para criar uma conexão com o banco de dados:

```go
db, err := conn.NewConn(dbConfig)
if err != nil {
    log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
}
defer db.Close()
```

**Como funciona:**
- A função constrói a string de conexão no formato esperado pelo driver especificado.
- A conexão é estabelecida utilizando o pacote `database/sql`.
- Qualquer erro é retornado imediatamente para tratamento.

---

### 3. Facilitar Requisições HTTP

O pacote `call` fornece uma função para executar requisições HTTP de maneira simplificada, com suporte para cabeçalhos, métodos e corpo de requisição.

#### Realizar uma Requisição HTTP

Use a função `MakeHTTPRequest` para enviar requisições HTTP:

```go
import "github.com/simpplify-org/GO-data-connector-lib/call"

url := "https://api.exemplo.com/endpoint"
method := "POST"
headers := map[string]string{
    "Authorization": "Bearer token_aqui",
    "Custom-Header": "Valor",
}
body := map[string]interface{}{
    "campo1": "valor1",
    "campo2": "valor2",
}

response, err := call.MakeHTTPRequest(url, method, headers, body)
if err != nil {
    log.Fatalf("Erro ao realizar requisição HTTP: %v", err)
}

log.Printf("Status Code: %d", response.StatusCode)
log.Printf("Resposta: %v", response.Body)
```

**Parâmetros:**
- `url`: URL do recurso.
- `method`: Método HTTP (ex.: `GET`, `POST`, `PUT`, `DELETE`).
- `headers`: Map de cabeçalhos para adicionar à requisição.
- `body`: Corpo da requisição, no formato de uma estrutura ou map (serializado automaticamente para JSON).

**Retorno:**
- `*HTTPResponse`: Estrutura contendo:
    - `StatusCode`: Código de status HTTP da resposta.
    - `Body`: Corpo da resposta, deserializado se for JSON.
    - `RawBody`: Corpo da resposta como `[]byte`.
    - `Error`: Erro, se ocorrer.

**Como funciona:**
- Serializa automaticamente o corpo da requisição para JSON.
- Adiciona cabeçalhos necessários, como `Content-Type`, se aplicável.
- Retorna o status HTTP e o corpo da resposta de maneira simples.

---

### 3. Amazon S3
   O pacote bucket permite criar, deletar, fazer upload e download de arquivos de um bucket S3. Também é preparado para testes com LocalStack sem precisar de credenciais reais.
   Inicialização do Cliente S3
```go
  import "github.com/simpplify-org/GO-data-connector-lib/bucket"
  
  s3Client, err := bucket.NewToS3(
  "AWS_ACCESS_KEY",
  "AWS_SECRET_KEY",
  "AWS_REGION",
  "NOME_DO_BUCKET",
  false, // false = produção, true = teste com LocalStack
  )
  if err != nil {
  log.Fatalf("Erro ao criar client S3: %v", err)
  }
  //Criar Bucket
  err = s3Client.CreateBucket(context.Background())
  if err != nil {
  log.Fatalf("Erro ao criar bucket: %v", err)
  }
  //Upload de Arquivo
  err = s3Client.UploadFile(context.Background(), "arquivo_remoto.txt", "./arquivo_local.txt")
  if err != nil {
  log.Fatalf("Erro ao fazer upload: %v", err)
  }
  //Download de Arquivo
  err = s3Client.DownloadFile(context.Background(), "arquivo_remoto.txt", "./arquivo_baixado.txt")
  if err != nil {
  log.Fatalf("Erro ao baixar arquivo: %v", err)
  }
  //Deletar Arquivo
  err = s3Client.DeleteFile(context.Background(), "arquivo_remoto.txt")
  if err != nil {
  log.Fatalf("Erro ao deletar arquivo: %v", err)
  }
  //Deletar Bucket
  err = s3Client.DeleteBucket(context.Background())
  if err != nil {
  log.Fatalf("Erro ao deletar bucket: %v", err)
  }
```

**Como funciona:**
- Para testes com LocalStack, basta passar true no último parâmetro do construtor.
- Todos os métodos usam o client já configurado, seja produção ou teste.
- Upload/Download usam arquivos locais para facilitar testes.

# Testes de Integração com AWS (LocalStack)

Este projeto usa **LocalStack** para rodar testes de integração de S3 sem precisar de credenciais reais da AWS.

### 4. Convite de primeiro acesso (AWS SES)

O pacote `firstaccessinvite` envia o convite do cedente pelo SES e concentra as constantes
compartilhadas entre GO-fidc-service e GO-contact-service (`Kind`, `StatusSent`,
`StatusDelivered`, `StatusNotDelivered`, `Subject`, tags `kind` e `documento`). A gravação do
convite fica atrás da interface `Store`, que cada serviço implementa com o seu banco; o pacote
não conhece o schema do FIDC.

```go
sender, err := firstaccessinvite.New(ctx, firstaccessinvite.Config{ /* SES_* */ }, store) // nil se FromEmail vazio
err = sender.Deliver(ctx, firstaccessinvite.Invite{Documento: cnpj, To: email, HTML: html, Origem: "contact"}, sendgrid)
```

`Deliver` usa o SES só com `FromEmail` preenchido (`SES_FROM_EMAIL`); senão usa o fallback
(`*email.Sendgrid`). Falha do SES é registrada como `NAO_ENTREGUE` **e devolvida**: quem chama
decide o próximo canal e, se ele enviar, chama `RecordAlternative`. `errors.Is(err,
firstaccessinvite.ErrNotRecorded)` significa que o e-mail saiu e só o registro falhou: não reenviar.

## Pré-requisitos

- Docker
- Docker Compose
- Go >= 1.20

O LocalStack irá expor o serviço S3 no endpoint padrão:

- **Endpoint:** http://localhost:4566
- **Access Key:** test
- **Secret Key:** test
- **Região:** us-east-1

## Estrutura do teste de integração S3

O teste está dentro de integration_test/s3_test.go:

- Cria um bucket temporário
- Faz upload de um arquivo local
- Faz download do arquivo do bucket
- Deleta o arquivo e o bucket

O código usa o **construtor unificado do S3** com flag isTest:

``go
  s3Client, err := bucket.NewToS3("test", "test", "us-east-1", "teste-bucket", true)
``

- true → indica que é teste (LocalStack)
- false → produção (AWS real)

## Rodando os testes

`` go test -v ./integration_test
``

### Observações

- Não é necessário ter credenciais da AWS para rodar esses testes.
- Os arquivos criados no teste (teste_local.txt, teste_baixado.txt) ficam no diretório local e podem ser apagados depois.
- O bucket usado no teste é temporário, então não interfere com buckets reais.

## Instalação

Adicione a biblioteca ao seu projeto:
```bash
go get github.com/simpplify-org/GO-data-connector-lib
```

---

## Tecnologias utilizadas
Esta biblioteca utiliza as seguintes dependências externas:

- [AWS SDK for Go V2](https://aws.github.io/aws-sdk-go-v2/): Para interações com a AWS.
- [Database/sql](https://pkg.go.dev/database/sql): Para gerenciamento de conexões com bancos de dados.
- [Net/http](https://pkg.go.dev/net/http): Para execução de requisições HTTP.

---

Se precisar de ajustes adicionais, é só avisar!