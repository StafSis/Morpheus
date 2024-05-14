# Morpheus
Toolkit de 'persistência' de Tokens de acesso (Bearer) utilizados por protocolo Oauth2, para acesso de recursos do sistema Betha Cloud.

A partir das ferramentas desse repositório, busca-se permitir a fácil obtenção de acesso aos dados do sistema Betha, por meio de Tokens de acesso 'auto-renováveis'.
Por **auto-renováveis** deve-se entender como um Token que, após expirado, será substituído por outro, sem a necessidade de insersão de senhas, ou credenciais.

Conjunto de módulos desenvolvidos:

- [ ] Conector com serviços Betha
- [ ] Interface de acesso a dados obtidos da Betha (Models/DTO/Adapters)
- [ ] TUI de interação e gerenciamento de serviços
- [ ] Camadas de distribuição de Token (seja por APIs de rede, ou processo - como IPC)
- [ ] SDKs, libs ou linkers para:
    - [ ] Java
    - [ ] Python
    - [ ] JavaScript
