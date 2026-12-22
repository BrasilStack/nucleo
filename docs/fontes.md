# Fontes e limites de validação — identificadores

Consultadas em **2026-12-22**. O registro aponta fontes oficiais; não substitui nova conferência antes de uso regulatório.

| Fonte | Evidência utilizada | Estado | Limites |
|---|---|---|---|
| [RFB — CNPJ Alfanumérico](https://www.gov.br/receitafederal/pt-br/acesso-a-informacao/acoes-e-programas/programas-e-atividades/cnpj-alfanumerico) | Página registra implantação em julho de 2026 e preservação dos CNPJs já emitidos. A notícia oficial informa que o primeiro alfanumérico foi emitido em 31/07/2026. | Consulta em 2026-12-22 | O tipo abaixo só verifica forma textual; não consulta cadastro nem emissão. |
| [RFB — Cálculo do DV do CNPJ Alfanumérico](https://www.gov.br/receitafederal/pt-br/centrais-de-conteudo/publicacoes/documentos-tecnicos/cnpj) e [manual PDF](https://www.gov.br/receitafederal/pt-br/centrais-de-conteudo/publicacoes/documentos-tecnicos/cnpj/manual-dv-cnpj.pdf/view) | Manual RFB/SERPRO descreve doze caracteres alfanuméricos e dois DVs numéricos, além do cálculo em módulo 11. | Página do documento informa atualização em 11/07/2025; consulta em 2026-12-22 | A implementação de BS-004 não calcula os DVs. O uso de exemplo abaixo é somente fixture de formato. |
| [Portal NF-e — Nota Técnica Conjunta DFe 2025.001, v1.00](https://www.nfe.fazenda.gov.br/Portal/exibirArquivo.aspx?AspxAutoDetectCookieSupport=1&conteudo=5ZkvIZt10mQ%3D) | Nota descreve CNPJ com 14 posições e fórmula para ambientes DFe. | Consulta em 2026-12-22 | O texto contém observação de que exclusão de I, O, U, Q e F precisa ser confirmada. Essa restrição não foi implementada nem presumida. |

## Escopo implementado
- CPF: forma canônica de 11 dígitos ASCII, apenas.
- CNPJ: forma canônica de 14 posições; as doze iniciais aceitam `A-Z`/`0-9` e as duas finais `0-9`, apenas.
- Formatação visual é uma representação derivada do valor armazenado.
- Nenhum identificador é convertido para inteiro; zeros à esquerda são preservados.
- Não há cálculo de DV, confirmação cadastral, validação de emissão ou normalização de caixa.
- Valores monetários usam coeficiente decimal inteiro e escala entre 0 e 18, conforme contrato BS-001. Código de moeda é verificado somente como três letras ASCII maiúsculas; não se consulta tabela ISO.

Não foi baixado nem redistribuído arquivo oficial. Hash não aplicável porque o conteúdo técnico não foi copiado ao repositório.
