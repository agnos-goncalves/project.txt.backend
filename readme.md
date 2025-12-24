| Camada          | Conceito / Função principal           | O que contém                                      | Dependência para |
| --------------- | ------------------------------------- | ------------------------------------------------- | ---------------- |
| **Domain**      | Núcleo do sistema / regras de negócio | Entidades, Value Objects, Interfaces              | Nenhuma          |
| **Application** | Casos de uso / lógica de negócio      | Serviços, casos de uso, fluxos de negócio         | Domain           |
| **Transport**   | Entrada/Saída do sistema              | Handlers HTTP/gRPC, rotas, DTOs                   | Application      |
| **Infra**       | Implementação de detalhes externos    | Repositórios, DB, cache, APIs externas            | Domain           |
| **Main / Wire** | Composição / ponto de inicialização   | Instanciação de serviços, handlers, rotas, config | Todas as camadas |
