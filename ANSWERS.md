
### 1. Como a pipeline é disparada?
A pipeline é disparada automaticamente através do evento `on: push` configurado no arquivo `ci.yml`, especificamente para a branch `main`. Isso significa que qualquer commit enviado ao repositório remoto ativa o workflow.

### 2. O que é um runner e qual seu papel?
O runner é o ambiente de execução que processa as instruções do arquivo YAML. Seu papel é baixar o código, configurar o ambiente e executar os comandos de build e teste.

### 3. Diferença entre binário e imagem Docker?
Buildar o binário gera um executável que depende das bibliotecas do sistema hospedeiro. Buildar a imagem Docker cria um pacote isolado e completo que contém o binário, todas as dependências necessárias e um sistema operacional mínimo, garantindo que a aplicação rode exatamente da mesma forma em qualquer lugar.

### 4. Por que usar Docker no CI?
O uso do Docker garante a consistência do ambiente, pois os testes rodam dentro de um container idêntico ao que será usado em produção, padronizando o ciclo de desenvolvimento.
