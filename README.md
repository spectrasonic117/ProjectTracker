# ProjectTracker

Tablero de proyectos estilo Trello con diseño Apple (materiales translúcidos, tipografía
del sistema, modo claro/oscuro) construido con **Astro + React + Tailwind CSS v4 + dnd-kit**,
corriendo sobre **Bun**.

## Desarrollo

```bash
bun install
bun run dev        # http://localhost:4321
```

## Producción (web)

```bash
bun run build
bun run preview
```

Otros comandos: `bun run check` (typecheck con `astro check`).

## App de escritorio (Go + Wails v3)

La app usa la misma interfaz que el sitio web, con diálogos nativos y acceso opcional a PostgreSQL/Neon.
En macOS necesitás **Go 1.26 o posterior**, Bun y Xcode Command Line Tools.

```bash
bun install --frozen-lockfile
bun run desktop:dev    # compila y abre la ventana; repetí para aplicar cambios
bun run desktop:build  # genera bin/ProjectTracker.app en macOS
```

En macOS, abrí `bin/ProjectTracker.app` desde Finder. El bundle tiene firma ad hoc para uso local;
no es un instalador notarizado. En Windows y Linux el script genera un ejecutable en `bin/`
y requiere las [dependencias de Wails](https://v3.wails.io/getting-started/installation/) para la plataforma.
Para recarga en vivo de la interfaz web, usá `bun run dev`.

### Pasar tus datos desde la app anterior

- **Tablero local:** en la app anterior, usá **Exportar datos (JSON)** en el pie de la barra lateral.
  Abrí ese archivo con **Importar datos (JSON)** en la app nueva y confirmá el reemplazo del tablero.
  El almacenamiento del webview no se copia automáticamente; conservá la app anterior hasta verificar el import.
- **Neon:** volvé a ingresar y probar la misma URL en **Ajustes de almacenamiento**. El esquema v2 no cambia.
  Si la base todavía usa el formato v1, la app lo migra en una transacción y conserva `app_state_v1_backup`.
  Las credenciales no se incluyen en el JSON del tablero. Hacé un respaldo antes de abrir una base de producción.

## Despliegue en GitHub Pages

El workflow [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml) compila y publica
automáticamente en **https://spectrasonic117.github.io/ProjectTracker/** con cada push a `master`.

- Requiere que en **Settings → Pages** la fuente sea **GitHub Actions** (solo la primera vez).
- El workflow define `PAGES_SITE` y `PAGES_BASE_PATH`; en local la app se sirve en la raíz sin afectarse.
- También se puede lanzar a mano desde la pestaña **Actions** («Deploy a GitHub Pages» → Run workflow).

## Funcionalidades

- **Espacios de trabajo** por proyecto: crear, renombrar, eliminar (con confirmación) y cambiar entre ellos.
- **Color del proyecto**: haz clic en el punto de color de la cabecera del kanban para abrir el selector
  (paleta de 8 colores + personalizado). El color viaja en el JSON al exportar/importar y se valida al importar.
- **Columnas**: crear, renombrar, eliminar (sus tarjetas vuelven al Inbox) y **reordenar arrastrando** la cabecera.
- **Tarjetas**: crear desde cualquier columna o desde el Inbox, editar (clic en la tarjeta → modal, o botón de pantalla completa), eliminar con confirmación.
- **Drag & drop** (dnd-kit): tarjetas entre columnas, dentro de una columna, del tablero al **Inbox** y del Inbox a cualquier columna.
- **Inbox fijo** en la barra lateral izquierda (siempre visible, no se desplaza con el tablero).
- **Barra lateral contraíble**: el botón de la cabecera la reduce a un riel fino con los espacios como círculos
  de color y su inicial (clic para cambiar de espacio); el kanban gana el ancho completo. El estado contraído
  se recuerda entre sesiones. Importar/exportar/tema viven en el pie de la barra y solo se muestran expandida.
- **Modo claro/oscuro** con botón; respeta `prefers-color-scheme` y se guarda la preferencia.
- **Exportar/Importar datos en JSON**: descarga todo el estado (espacios, columnas, tarjetas e Inbox) como
  `project-tracker-AAAA-MM-DD.json` y restaura el estado desde un archivo, con confirmación previa y validación
  del formato (los ids huérfanos se descartan automáticamente). Ideal para mover los datos entre computadoras.
- Persistencia en **localStorage** (clave `project-tracker/state/v1`).

## Persistencia y verificación

El estado vive en `src/lib/store.tsx`. La app guarda en `localStorage` por defecto;
la versión de escritorio puede usar PostgreSQL a través de `internal/desktop` e `internal/database`.
En el navegador se mantienen la importación y exportación web, sin acceso nativo a PostgreSQL.

```bash
bun run check
bun run build             # genera dist/, que Go embebe en la app de escritorio
go test ./...
```

Las pruebas de integración de PostgreSQL se ejecutan con
`PROJECTTRACKER_TEST_PG_SOCKET=/ruta/al/socket go test ./internal/database -count=1 -v`.
Usá un servidor descartable con una base `projecttracker_test`; las pruebas crean y eliminan
sus propios esquemas. Sin esa variable se omiten las pruebas de integración.

## Estructura

```
src/
├── lib/
│   ├── types.ts        # AppState, Workspace, Column, Card
│   ├── storage.ts      # loadState/saveState (punto de intercambio para la DB)
│   ├── store.tsx       # reducer + contexto + selectors (useBoard)
│   ├── confirm.tsx     # diálogos de confirmación reutilizables (useConfirm)
│   ├── useTheme.ts     # tema claro/oscuro
│   └── useSidebar.ts   # estado contraído/expandido de la barra lateral
├── components/
│   ├── App.tsx         # DndContext, drag&drop entre contenedores, DragOverlay
│   ├── Sidebar.tsx     # barra fija: espacios de trabajo + Inbox droppable
│   ├── Board.tsx       # cabecera del espacio + columnas + «Añadir columna»
│   ├── Column.tsx      # columna sortable (cabecera arrastrable, renombrar, borrar)
│   ├── Card.tsx        # tarjeta sortable + compositor de nuevas tarjetas
│   └── CardEditor.tsx  # editor en modal y a pantalla completa
├── layouts/Layout.astro
├── pages/index.astro
└── styles/global.css   # Tailwind v4 + clases compartidas estilo Apple
main.go                 # ventana y archivos web embebidos
internal/desktop/       # servicio Wails y diálogos de archivos
internal/database/      # PostgreSQL: esquema, lecturas, escrituras y migración
build/                  # iconos y metadatos del bundle macOS
scripts/desktop.ts      # compilación y empaquetado
```
