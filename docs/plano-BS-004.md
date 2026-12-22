# Plano BS-004 — tipos fundamentais

Status: implementação local em revisão

## Objetivo
Implementar identificadores como strings, dinheiro decimal exato e erros tipados, alinhado ao contrato BS-001.

## Decisão de implementação
Código Go segue a recomendação da ADR BS-001, que continua sujeita a revisão do mantenedor. O PR não interpreta essa escolha como decisão irreversível de stack.

## Evidências
- `identificador.go`: CPF/CNPJ textuais, zeros à esquerda, validação estrutural e formatação.
- `dinheiro.go`: decimal exato com `big.Int`, escala explícita e sem float.
- `erro.go`: códigos de erro tipados.
- `nucleo_test.go`: casos sintéticos, inclusive formato CNPJ alfanumérico.
- `docs/fontes.md`: fontes consultadas, data, evidência, estado e limitações.

## Limites
Não calcula dígitos verificadores, não consulta cadastros e não valida emissão. Observação não confirmada sobre letras excluídas não é usada como regra. A moeda recebe validação sintática, sem consulta a catálogo ISO. Não há aritmética monetária nem arredondamento.

## Verificação
`gofmt -w identificador.go dinheiro.go erro.go nucleo_test.go` e `go test ./...`.
