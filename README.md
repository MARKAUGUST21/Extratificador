# Extratificador

Sistema para cálculo de medidas com desconto baseado no ciclo 6x2.

## Estrutura do Projeto

```
extratificador/
├── cmd/
│   └── cli/
│       └── main.go          # Aplicação principal
├── internal/
│   ├── model/
│   │   └── medidas.go       # Definições de tipos e estruturas
│   ├── service/
│   │   └── calculo.go       # Lógica de negócio para cálculos
│   └── storage/
│       └── json_storage.go  # Persistência de dados em JSON
├── go.mod                   # Dependências do projeto
└── README.md                # Este arquivo
```

## Funcionalidades

- **Dia 1**: Cadastro das medidas base
- **Dias 2-3**: Aplicação de desconto de 5 cm
- **Dias 4-6**: Aplicação de desconto de 7 cm

## Como Executar

1. Certifique-se de ter Go 1.21+ instalado
2. Execute o comando:
   ```bash
   go run cmd/cli/main.go
   ```

## Uso

1. Escolha o dia do ciclo (1-6)
2. Para o primeiro dia, insira as medidas base no formato: `código valor`
   - Exemplo: `1301 192`
   - Digite `fim` para encerrar
3. Para os demais dias, o sistema aplicará automaticamente o desconto

## Exemplo de Saída

```
----------- Lista de Extratificação ------------
1 - Primeiro dia (cadastrar base)
2 - Segundo dia
3 - Terceiro dia
4 - Quarto dia
5 - Quinto dia
6 - Sexto dia

Escolha o dia (1..6): 1

Digite as medidas base (código e valor em cm).
Ex.: 1301 192   |   1302 186
Digite 'fim' para encerrar.

Entrada: 1301 192
Entrada: 1302 186
Entrada: fim
Medidas base salvas em medidas.json.
```
