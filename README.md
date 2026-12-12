# sidraCLI

![Linux](https://img.shields.io/badge/Linux-2D353B?logo=linux&logoColor=white)
![Go 1.25 o posterior](https://img.shields.io/badge/Go-1.25%2B-007D9C?logo=go&logoColor=white)
![Bubble Tea](https://img.shields.io/badge/Bubble%20Tea-865785)
![Electron de castLabs](https://img.shields.io/badge/Electron-castLabs-355D73?logo=electron&logoColor=white)
![Node-API](https://img.shields.io/badge/Node--API-52763B?logo=nodedotjs&logoColor=white)
![MusicKit](https://img.shields.io/badge/MusicKit-B53E53?logo=applemusic&logoColor=white)
![MPRIS](https://img.shields.io/badge/MPRIS-36695D)
[![GPL 3.0](https://img.shields.io/badge/Licencia-GPLv3-2D353B)](LICENSE)

Cliente de Apple Music para la terminal de Linux. Explora tu biblioteca, organiza la cola y sigue las letras sincronizadas con traducción y pronunciación. Usa los atajos de Vim de lazycider y el motor de reproducción de Sidra en una sola aplicación.

![Playlist j-rock en sidraCLI con la biblioteca, la portada y la cola de reproducción](assets/sidraCLI/main.png)

## Inicio rápido

En una sesión gráfica de Linux, instala los [requisitos de compilación](#compilación-y-pruebas) y ejecuta estos comandos.

```sh
git clone https://github.com/stiffis/sidraCLI.git
cd sidraCLI
make build
./sidraCLI --check
./sidraCLI --login
```

La comprobación busca «Bach» en el catálogo real de tu región e imprime el título y el artista de un resultado. No reproduce audio. La primera descarga de los componentes multimedia puede tardar.

Con `--login`, la ventana de Apple Music se abre junto a la TUI. Inicia sesión en esa ventana y vuelve a la terminal. Puedes cerrar la ventana para ocultarla y seguir escuchando. Para los siguientes arranques basta con `./sidraCLI`. La sesión de Apple se guarda en el perfil propio de sidraCLI. La reproducción completa requiere una cuenta con acceso a Apple Music.

## Atajos

| Teclas | Acción |
| --- | --- |
| `g`, después `/` | Buscar canciones, artistas, álbumes y playlists en el catálogo. Escribe al menos dos caracteres para ver sugerencias. Tab recorre las opciones e Intro busca. |
| `j` / `k`, `Intro` | Seleccionar una canción en los resultados y reproducirla. |
| `Espacio`, `>` / `<` | Pausar o reanudar, avanzar o retroceder. |
| `gq`, después `gt` dentro de la cola | Mostrar u ocultar la cola y alternar a su historial. Con la cola visible, `Ctrl+w` seguido de `l` enfoca el panel derecho. En la cola, usa `/` para buscar por título o artista y `n` para ir a la siguiente coincidencia. |
| `ga` | Abrir las acciones de la canción seleccionada. |
| `[E` | Mover la canción seleccionada al primer lugar de las próximas. |
| `a` / `A` | Añadir la selección a continuación o al final de la cola. |
| `]e` / `[e`, `x` | Mover o quitar la entrada seleccionada en la cola. |
| `:queue clear`, `u` / `Ctrl+r` | Vaciar las siguientes canciones, deshacer o rehacer la edición. |
| `gl`, `gs`, `g?` | Abrir letras, ajustes o ayuda. |
| `Ctrl+c` | Salir de la aplicación y cerrar el motor de audio. |

## Letras y karaoke

Pulsa `gl` para abrir la letra de la canción que suena. Desde el panel central, pulsa `Ctrl+w` y luego `l` para enfocar la letra. Activa la traducción con `t` o la pronunciación en alfabeto latino con `p`. Puedes ver ambas debajo del verso original cuando Apple Music las ofrece para esa canción.

| Traducción al español | Pronunciación del japonés |
| :---: | :---: |
| <img src="assets/sidraCLI/lyrics.png" alt="Verso en inglés con su traducción al español de México" width="320"> | <img src="assets/sidraCLI/karaoke.png" alt="Verso en japonés con su pronunciación en alfabeto latino" width="320"> |

Las tres capturas muestran sidraCLI en Kitty con el tema Everforest, datos de Apple Music y una posición de reproducción simulada.

En letras sincronizadas, selecciona un verso con `j` o `k` y pulsa Intro para saltar a su inicio. Si la música está en pausa, puedes elegir dónde reanudarla. `gc` vuelve a seguir el verso actual.

El idioma de traducción inicial es español. Para cambiarlo, abre `gs` → **Letras → Idioma de traducción**, pulsa `cc`, escribe un código como `fr` o `pt-BR` y pulsa Intro. También puedes escribir `:set lyricslanguage=pt-BR`. El cambio se guarda y se aplica a la canción abierta. Si activas la traducción y no está disponible, el panel indica el idioma solicitado. La variable `SIDRACLI_LYRICS_LANGUAGE` tiene prioridad para esa ejecución.

## Inicio, biblioteca y escritorio

Inicio reúne la música fijada, el historial reciente, las recomendaciones que devuelva tu cuenta y las listas de éxitos de tu región. Las búsquedas del catálogo ofrecen nombres de artistas y canciones mientras escribes.

Tus playlists de Apple Music aparecen en la barra lateral. Pulsa `Ctrl+w` y luego `h` para enfocar ese panel desde la página principal. Selecciona una lista con `j` o `k` y pulsa Intro para ver sus canciones. Pulsa `R` para actualizar la biblioteca después de iniciar sesión o guardar una lista en otro dispositivo.

En Biblioteca puedes abrir Canciones, Álbumes, Artistas y Añadido recientemente. Las listas largas cargan la página siguiente al acercarte al final. Al abrir un artista verás sus álbumes. Reproducir desde el encabezado del artista inicia su primer álbum disponible. El adaptador también incluye posición, volumen, repetición, aleatorio e historial reciente. Las páginas editoriales quedan pendientes. Los ajustes permiten elegir también los adaptadores heredados para Cider, MPD o MPRIS. Más atajos en la [referencia de teclado](docs/keybindings.md).

Selecciona una canción en los resultados, la biblioteca o la cola y pulsa `ga`. El encabezado del menú identifica la canción. Puedes marcarla como favorita, guardarla en tu biblioteca o elegir una playlist. Si creas una nueva, escribe su nombre y pulsa Intro para guardarla con esa primera canción.

El reproductor integrado se anuncia en el bus de sesión de Linux como `org.mpris.MediaPlayer2.sidraCLI`. Con sidraCLI abierto y una canción cargada, puedes probarlo desde otra terminal.

```sh
playerctl --player=sidraCLI metadata xesam:title
playerctl --player=sidraCLI play-pause
playerctl --player=sidraCLI next
```

## Compilación y pruebas

La TUI de Go se compila como una biblioteca nativa y se carga en el proceso principal de Electron mediante Node-API. El código de Sidra controla MusicKit dentro del proceso aislado que renderiza Apple Music. La comunicación interna usa llamadas en memoria y los canales privados de Chromium. Puedes ejecutar sidraCLI con Cider y Sidra cerrados.

Necesitas Go 1.25 o posterior, un compilador de C, las cabeceras de Node-API, GNU Make, curl, unzip, sha256sum y flock. `make build` descarga Electron de CastLabs para Linux x86_64 o arm64, verifica el SHA-256 de esa arquitectura y construye el módulo nativo en `build/`. Si las cabeceras están en otro lugar, usa `make NODE_INCLUDE=/ruta/a/node build`. Para ejecutar el reproductor necesitas las bibliotecas de escritorio de Electron, conexión a Internet y una sesión gráfica.

El archivo `./sidraCLI` es el script de arranque que Git conserva en el repositorio. Para compilar la aplicación completa usa `make build`. Si solo quieres comprobar la compilación del ejecutable de Go, usa `go build -o build/sidraCLI ./cmd/sidraCLI` para evitar sobrescribir el script. Git ignora `build/`, `bin/`, `dist/`, `out/` y los módulos nativos compilados.

```sh
make test
```

Las pruebas requieren también Node.js y Python 3. Incluyen la suite de Go, los contratos de MusicKit y un recorrido con teclado en un pseudoterminal. Este último usa la biblioteca Go real con una sesión musical simulada. Si están instalados `dbus-run-session` y `playerctl`, también comprueba el control multimedia en un bus privado. La comprobación `--check` usa la misma biblioteca con el runtime y el catálogo reales.

Para invocarlo como `sidraCLI` desde cualquier directorio, ejecuta `./install.sh`. El instalador crea un enlace en `~/.local/bin` que apunta a este proyecto. La TUI guarda su configuración y estado en `$XDG_CONFIG_HOME/sidraCLI`. En Ajustes puedes elegir idioma, apariencia y proveedores de letras. Los proveedores externos habilitados reciben metadatos de la canción para buscar sus letras.

## Ramas y versiones

| Referencia | Uso |
| --- | --- |
| [`main`](https://github.com/stiffis/sidraCLI/tree/main) | Rama predeterminada para el desarrollo y las contribuciones. Conserva el historial de lazycider, los cambios de sidraCLI y las capturas originales de `assets/`. |
| [`publicacion`](https://github.com/stiffis/sidraCLI/tree/publicacion) | Rama con historial independiente. Reúne las versiones preparadas del código fuente, los avisos de licencia y las capturas actuales de `assets/sidraCLI/`. |
| [`v0.1.0`](https://github.com/stiffis/sidraCLI/tree/v0.1.0) | Primera etiqueta de código fuente en `publicacion`. Para compilar esa versión, ejecuta `git switch --detach v0.1.0` antes de `make build`. |

La visibilidad en GitHub se aplica a todo el repositorio. Ambas ramas comparten el mismo nivel de acceso.

## Licencia y procedencia

sidraCLI es un proyecto independiente. El código del proyecto en su conjunto se distribuye bajo GNU GPL versión 3 (`GPL-3.0-only`). Los días 11 y 12 de diciembre de 2026 se adaptó la TUI de lazycider y se integró el controlador de Sidra. Los titulares de los componentes conservan sus derechos. [Licencia del proyecto](LICENSE) · [Componentes y distribución](docs/distribucion.md).

La TUI parte de [lazycider](https://github.com/stiffis/lazycider), revisión `d647be2`, con su [licencia](LICENSE). El controlador MusicKit procede de [Sidra 1.3.3](https://github.com/wimpysworld/sidra/tree/1ac2692ec35e086b2e705915e9eac5d0d596478c), con [licencia Blue Oak](engine/upstream/LICENSE). La copia integrada expone la cola al adaptador del mismo documento, comunica los errores de MusicKit y aplica las ediciones de cola por aparición de la canción. El runtime está fijado a [Electron de CastLabs 45.2.1+wvcus](https://github.com/castlabs/electron-releases/releases/tag/v45.2.1%2Bwvcus). La cuenta conserva su historial en Apple Music. [Documentación de pistas recientes](https://developer.apple.com/documentation/applemusicapi/get-v1-me-recent-played-tracks).

La [auditoría](docs/security-audit.md) y las [mediciones de rendimiento](docs/render-performance.md) documentan la revisión heredada de lazycider.
