# sidraCLI

Cliente de Apple Music para la terminal de Linux. Conserva la interfaz y los atajos de lazycider v2. La TUI de Go se compila como una biblioteca nativa y se carga en el proceso principal de Electron mediante Node-API. El código de Sidra controla MusicKit dentro del proceso aislado que renderiza Apple Music. La comunicación interna usa llamadas en memoria y los canales privados de Chromium. Puedes cerrar Cider y Sidra antes de arrancar.

## Probarlo

Desde la raíz del proyecto, en una sesión gráfica de Linux:

```sh
make build
./sidraCLI --check
./sidraCLI --login
```

La comprobación busca «Bach» en el catálogo real de tu región e imprime el título y el artista de un resultado. No reproduce audio. La primera descarga de los componentes multimedia puede tardar.

Con `--login`, la ventana de Apple Music se abre junto a la TUI. Inicia sesión en esa ventana y vuelve a la terminal. Puedes cerrar la ventana para ocultarla y seguir escuchando. Para los siguientes arranques basta con `./sidraCLI`. La sesión de Apple se guarda en el perfil propio de sidraCLI. La reproducción completa requiere una cuenta con acceso a Apple Music.

| Teclas | Acción |
| --- | --- |
| `g`, después `/` | Buscar canciones, artistas, álbumes y playlists en el catálogo. Escribe el nombre y pulsa Intro. |
| `j` / `k`, `Intro` | Seleccionar una canción en los resultados y reproducirla. |
| `Espacio`, `>` / `<` | Pausar o reanudar, avanzar o retroceder. |
| `gq`, después `gt` dentro de la cola | Mostrar u ocultar la cola y alternar a su historial. Con la cola visible, `Ctrl+w` seguido de `l` enfoca el panel derecho. Sidra muestra una ventana de hasta 21 entradas alrededor de la pista actual. |
| `a` / `A` | Añadir la selección a continuación o al final de la cola. |
| `]e` / `[e`, `x` | Mover o quitar la entrada seleccionada en la cola. |
| `:queue clear`, `u` / `Ctrl+r` | Vaciar las siguientes canciones, deshacer o rehacer la edición. |
| `gl`, `gs`, `g?` | Abrir letras, ajustes o ayuda. |
| `Ctrl+c` | Salir de la aplicación y cerrar el motor de audio. |

Para ver la letra de la canción que suena, pulsa `g` y luego `l`. Si el foco está en otro panel, pulsa `Ctrl+w` y luego `l`. Dentro de Letras, `t` muestra u oculta la traducción y `p` la pronunciación en alfabeto latino. Puedes activar ambas a la vez. Se muestran debajo del verso original cuando Apple Music las ofrece para esa canción. La traducción se pide en español por defecto. Para pedir otro idioma, inicia el programa con `SIDRACLI_LYRICS_LANGUAGE=en ./sidraCLI`.

Tus playlists de Apple Music aparecen en la barra lateral. Pulsa `Ctrl+w` y luego `h` para enfocar ese panel desde la página principal. Selecciona una lista con `j` o `k` y pulsa Intro para ver sus canciones. Pulsa `R` para actualizar la biblioteca después de iniciar sesión o guardar una lista en otro dispositivo.

En Biblioteca puedes abrir Canciones, Álbumes, Artistas y Añadido recientemente. Las listas largas cargan la página siguiente al acercarte al final. Al abrir un artista verás sus álbumes. Reproducir desde el encabezado del artista inicia su primer álbum disponible. El adaptador también incluye posición, volumen, repetición, aleatorio e historial reciente. Las páginas editoriales quedan pendientes. Los ajustes permiten elegir también los adaptadores heredados para Cider, MPD o MPRIS. Más atajos en la [referencia de teclado](docs/keybindings.md).

## Pendientes

- [ ] **Elegir el idioma de traducción en Ajustes → Letras.** Guardar la preferencia por separado del idioma de la interfaz y aplicarla a la canción abierta y a las siguientes. Si Apple Music carece de traducción en ese idioma, mostrar la letra original e indicar qué idioma se pidió.
- [ ] **Guardar canciones y gestionar playlists.** Añadir un menú de acciones para la canción seleccionada en búsqueda, cola o biblioteca. Desde ahí se podrá marcar como favorita, guardarla en la biblioteca y añadirla a una playlist existente o nueva.
- [ ] **Navegar la cola completa.** Cargar por páginas las entradas que quedan fuera de la ventana actual de 21, buscarlas y mover una para que suene después de la canción actual.
- [ ] **Controlar sidraCLI desde el escritorio Linux.** Publicar el reproductor con su propio nombre MPRIS para usar las teclas multimedia, los controles de los auriculares y `playerctl`.
- [ ] **Saltar a un verso desde Letras.** Seleccionar una línea sincronizada con `j` o `k` y pulsar Intro para reproducir desde ese instante, también cuando se muestra la traducción o la pronunciación.
- [ ] **Descubrir música desde Inicio y búsqueda.** Mostrar recomendaciones personales y listas de éxitos de la región de la cuenta en Inicio. Sugerir artistas y canciones mientras se escribe en la búsqueda del catálogo.

## Compilación y pruebas

Necesitas Go 1.25 o posterior, un compilador de C, las cabeceras de Node-API, GNU Make, curl, unzip, sha256sum y flock. `make build` descarga Electron de CastLabs para Linux x86_64 o arm64, verifica el SHA-256 de esa arquitectura y construye el módulo nativo en `build/`. Si las cabeceras están en otro lugar, usa `make NODE_INCLUDE=/ruta/a/node build`. Para ejecutar el reproductor necesitas las bibliotecas de escritorio de Electron, conexión a Internet y una sesión gráfica.

```sh
make test
```

Las pruebas requieren también Node.js y Python 3. Incluyen la suite de Go, los contratos de MusicKit y un recorrido con teclado en un pseudoterminal. Este último usa la biblioteca Go real con una sesión musical simulada. La comprobación `--check` usa la misma biblioteca con el runtime y el catálogo reales.

Para invocarlo como `sidraCLI` desde cualquier directorio, ejecuta `./install.sh`. El instalador crea un enlace en `~/.local/bin` que apunta a este proyecto. La TUI guarda su configuración y estado en `$XDG_CONFIG_HOME/sidraCLI`. En Ajustes puedes elegir idioma, apariencia y proveedores de letras. Los proveedores externos habilitados reciben metadatos de la canción para buscar sus letras.

## Procedencia

La TUI parte de [lazycider](https://github.com/stiffis/lazycider), revisión `d647be2`, con su [licencia](LICENSE). El controlador MusicKit procede de [Sidra 1.3.3](https://github.com/wimpysworld/sidra/tree/1ac2692ec35e086b2e705915e9eac5d0d596478c), con [licencia Blue Oak](engine/upstream/LICENSE). La copia integrada expone la cola al adaptador del mismo documento, comunica los errores de MusicKit y aplica las ediciones de cola por aparición de la canción. El runtime está fijado a [Electron de CastLabs 45.2.1+wvcus](https://github.com/castlabs/electron-releases/releases/tag/v45.2.1%2Bwvcus). La cuenta conserva su historial en Apple Music. [Documentación de pistas recientes](https://developer.apple.com/documentation/applemusicapi/get-v1-me-recent-played-tracks).

La [auditoría](docs/security-audit.md) y las [mediciones de rendimiento](docs/render-performance.md) documentan la revisión heredada de lazycider.
