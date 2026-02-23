# User CRUD API

Uma API REST completa de CRUD para gerenciamento de usuários, desenvolvida em **Go** com **Gin-Gonic**, **MongoDB** e autenticação **JWT**.

## 📋 Sobre o Projeto

Este projeto implementa uma API robusta e profissional para criar, ler, atualizar e deletar usuários com as seguintes funcionalidades:

- ✅ Autenticação com JWT
- ✅ Validação de dados estruturada
- ✅ Tratamento de erros padronizado
- ✅ Integração com MongoDB
- ✅ Documentação Swagger/OpenAPI
- ✅ Containerização com Docker
- ✅ Logging estruturado
- ✅ Criptografia de senhas

## 🚀 Tecnologias

- **Go 1.25.0** - Linguagem de programação
- **Gin-Gonic** - Framework web de alta performance
- **MongoDB** - Banco de dados NoSQL
- **JWT** - Autenticação segura
- **Docker & Docker Compose** - Containerização
- **Swagger/OpenAPI** - Documentação automática

## 📦 Dependências Principais

```
github.com/gin-gonic/gin - Web framework
go.mongodb.org/mongo-driver - Driver MongoDB
github.com/golang-jwt/jwt - JWT authentication
github.com/go-playground/validator - Data validation
```

## 🛠️ Instalação

### Pré-requisitos

- Go 1.25.0 ou superior
- Docker e Docker Compose
- MongoDB (ou use o Docker Compose provided)

### Setup Local

1. Clone o repositório:

```bash
git clone <repository-url>
cd crud
```

2. Instale as dependências:

```bash
go mod download
```

3. Configure as variáveis de ambiente (crie um arquivo `.env`):

```env
MONGODB_URL=mongodb://root:example@localhost:27017
MONGODB_USER_DB=users_db
MONGODB_USER_COLLECTION=users
JWT_SECRET_KEY=your-secret-key-here
```

4. Inicie com Docker Compose:

```bash
docker-compose up -d
```

5. Execute a aplicação:

```bash
go run main.go init_dependencies.go
```

A API estará disponível em `http://localhost:8080`

## 🐳 Docker

### Construir a imagem

```bash
docker build -t user-crud-api .
```

### Executar com Docker Compose

```bash
docker-compose up
```

Serviços disponíveis:
- **API**: http://localhost:8080
- **Mongo Express**: http://localhost:8081
- **MongoDB**: localhost:27017

## 📚 Endpoints

### Autenticação
- `POST /api/users/login` - Fazer login e obter token JWT

### Usuários
- `POST /api/users` - Criar novo usuário
- `GET /api/users/:id` - Buscar usuário por ID
- `PUT /api/users/:id` - Atualizar usuário
- `DELETE /api/users/:id` - Deletar usuário

## 📖 Documentação API

A documentação Swagger está disponível em:

```
http://localhost:8080/swagger/index.html
```

Para gerar/atualizar o Swagger:

```bash
swag init
```

## 🏗️ Estrutura do Projeto

```
├── main.go                          # Ponto de entrada
├── init_dependencies.go             # Inicialização de dependências (DI)
├── docker-compose.yaml              # Configuração Docker Compose
├── Dockerfile                       # Configuração Docker
├── go.mod                          # Dependências do módulo
├── docs/                           # Documentação Swagger
├── src/
│   ├── configuration/              # Configurações (DB, Logger, Validators)
│   │   ├── database/
│   │   │   └── mongodb/
│   │   ├── logger/
│   │   ├── rest_err/               # Tratamento de erros
│   │   └── validation/
│   ├── controller/                 # Handlers HTTP
│   │   ├── routes/                 # Definição de rotas
│   │   ├── model/
│   │   │   ├── request/            # Modelos de entrada
│   │   │   └── response/           # Modelos de saída
│   ├── model/                      # Lógica de domínio
│   │   ├── repository/             # Camada de dados
│   │   │   └── entity/             # Entidades do banco
│   │   ├── service/                # Lógica de negócio
│   │   └── *.go                    # Interfaces de domínio
│   ├── view/                       # Conversão de respostas
│   └── test/                       # Testes
└── README.md                       # Este arquivo
```

## 🔐 Autenticação

O projeto utiliza JWT (JSON Web Tokens) para autenticação segura. O token deve ser passado no header `Authorization`:

```
Authorization: Bearer <seu-token-jwt>
```

## 🧪 Testes

Para executar os testes:

```bash
go test ./...
```

## 🛡️ Tratamento de Erros

A API retorna erros estruturados:

```json
{
  "message": "Mensagem de erro",
  "code": "CÓDIGO_ERRO"
}
```

## 📝 Convenções de Código

- **Clean Architecture** - Separação clara de responsabilidades
- **Repository Pattern** - Abstração da camada de dados
- **Dependency Injection** - Gerenciamento de dependências
- **Interface-based design** - Uso extensivo de interfaces Go

## 🤝 Contribuindo

1. Faça um fork do projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📄 Licença

Este projeto está licenciado sob a Licença MIT - veja o arquivo [LICENSE](LICENSE) para detalhes.

## 👨‍💻 Autor

**Diana Pontes**

---

**Desenvolvido com ❤️ em Go**
