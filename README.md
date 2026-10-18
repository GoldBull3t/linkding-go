# linkding-go ⚡

Uma reescrita completa e ultra-otimizada do **[linkding](https://github.com/sissbruecker/linkding)** em **Go**, construída como uma **Personal Workstation moderna, fluida e ultra-rápida**, inspirada no modelo que o **Vaultwarden** fez para o Bitwarden.

Projetada com uma interface moderna estilo Linear/Raycast, atalhos de teclado de alta produtividade (Vim-style), painel completo de preferências, e consumo em repouso de **apenas ~13 MB de RAM** (uma redução de mais de **95%** em relação aos 300 MB do Django original).

---

## 🚀 Principais Funcionalidades

- **Personal Workstation SPA:** Transições instantâneas com latência de resposta sub-milissegundo (<2ms).
- **Consumo Mínimo de Recursos:** Consome apenas **~13 MB de RAM** em repouso (vs 300 MB do Linkding original).
- **Command Palette Estilo Raycast (`⌘K` / `Ctrl+K`):** Menu Spotlight para busca instantânea, navegação de tags, alternância de tema e ações rápidas.
- **Navegação por Teclado Completa (Vim / Linear):**
  - `J` / `K` (ou `↓` / `↑`): Navegar na lista de links
  - `Space`: Abrir Zen Inspector & leitor lateral
  - `Enter` / `O`: Abrir link
  - `E`: Editar link
  - `U`: Alternar estado de "Ler Mais Tarde" (Unread)
  - `A`: Arquivar / Desarquivar
  - `X`: Selecionar para ações em lote
  - `1` / `2`: Alternar entre Lista Densa e Grelha Bento
  - `/`: Focar na barra de busca
  - `?`: Abrir modal de atalhos
- **Painel de Definições Completo (100% Linkding Compatible):**
  - **Profile:** Alteração de password e gestão do token de API (com 1-clique para cópia ou regeneração).
  - **Appearance:** Tema (Auto/Dark/Light), formato de data (Relative/Absolute/Hidden), formato de descrição (Inline/Separate), exibir URLs, notas permanentes, personalização de botões de ação e paginação sticky.
  - **Search & Tags:** Pesquisa estrita (`#tag`) ou ampla, agrupamento alfabético de tags (A-Z) e **Regras de Auto-Tagging** avaliadas em tempo real ao colar links.
  - **Integrations:** Suporte a Favicons em alta resolução, Preview Images e integração direta com o Wayback Machine do **Internet Archive**.
  - **Sharing:** Partilha de bookmarks com outros utilizadores e links públicos (`/bookmarks/shared`).
  - **Custom CSS:** Injeção de CSS personalizado ao vivo no documento sem recarregar a página.
  - **Import / Export:** Importação e exportação padrão Netscape HTML (compatível com Chrome, Firefox, Safari e Linkding original).
- **100% Compatível com a Extensão Oficial do Linkding:** A API REST (`/api/bookmarks/`, `/api/tags/`, `/api/user/profile/`) é rigorosamente compatível com as extensões oficiais do Chrome e Firefox.

---

## 📊 Comparativo de Desempenho

| Métrica | Linkding Original (Python) | linkding-go (Go + Modern SPA) |
| :--- | :--- | :--- |
| **Linguagem / Stack** | Python 3.13 + Django + uWSGI + Huey | **Go puro (sem CGO) + SQLite WAL** |
| **Processos no Container** | 5 processos simultâneos | **1 único processo** |
| **Consumo de Memória (RAM)** | **~280 MB - 320 MB** | **~13 MB** (-95.7%) |
| **Latência de Resposta** | 25 - 80 ms | **0.5 - 2.3 ms** |
| **Tamanho da Imagem Docker** | ~400 MB a 1.2 GB | **~25 MB** |

---

## 🐳 Como Executar com Docker

### 1. Usando a Imagem Pronta (GitHub Container Registry)
```bash
docker run -d \
  --name linkding \
  -p 9090:9090 \
  -v linkding_data:/data \
  --restart unless-stopped \
  ghcr.io/goldbull3t/linkding-go:latest
```

### 2. Usando Docker Compose
Crie um ficheiro `docker-compose.yml`:
```yaml
services:
  linkding:
    image: ghcr.io/goldbull3t/linkding-go:latest
    container_name: linkding
    restart: unless-stopped
    ports:
      - "9090:9090"
    volumes:
      - linkding_data:/data
    environment:
      - LD_SUPERUSER_NAME=admin
      - LD_SUPERUSER_PASSWORD=admin123

volumes:
  linkding_data:
```

Inicie o container:
```bash
docker compose up -d
```

### 3. Construir Localmente a Imagem Docker
```bash
docker build -t linkding-go:latest .
docker run -d -p 9090:9090 -v linkding_data:/data linkding-go:latest
```

Aceda a **`http://localhost:9090`**:
- **Utilizador inicial:** `admin`
- **Palavra-passe inicial:** `admin123`

---

## 🔌 Conectar a Extensão de Navegador Oficial

1. No `linkding-go`, prima `⌘K` ou abra as **Definições** (ícone de engrenagem).
2. Na aba **Profile**, copie o seu **API Token**.
3. Abra as opções da extensão oficial do Linkding no Chrome ou Firefox:
   - **Base URL:** `http://localhost:9090` (ou o seu domínio com HTTPS)
   - **API Token:** Cole o token copiado.
4. Pronto! A extensão adiciona e sincroniza links instantaneamente.

---

## 📄 Licença

Distribuído sob licença MIT. Inspirado no projeto original [linkding](https://github.com/sissbruecker/linkding) de Stephan Issbrücker.
