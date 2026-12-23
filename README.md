<!-- brasilstack-brand:start -->
<p align="center">
  <img src="assets/branding/header.svg" alt="Núcleo | BrasilStack" width="100%">
</p>
<p align="center">
  <img src="assets/branding/badge-projeto.svg" alt="Projeto: BrasilStack">
  <img src="assets/branding/badge-idioma.svg" alt="Idioma: PT-BR">
  <img src="assets/branding/badge-area.svg" alt="Domínio: Plataforma">
  <img src="assets/branding/badge-tipo.svg" alt="Tipo: Produto">
</p>
<!-- brasilstack-brand:end -->

# nucleo

Identificadores nacionais, valores monetários, datas e endereços.

Projeto em planejamento; não utilizar como fonte oficial ou em produção.

## Tipos iniciais em proposta

O pacote Go contém formas textuais para CPF/CNPJ, dinheiro decimal exato e erros tipados. `docs/fontes.md` registra as referências consultadas para CNPJ alfanumérico e os limites: estes tipos verificam estrutura, não DV ou existência cadastral. Não são biblioteca certificada nem autorização para uso em obrigações reais.

Execute os testes locais com:

```sh
go test ./...
```
