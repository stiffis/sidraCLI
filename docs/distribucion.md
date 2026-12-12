# Distribución de sidraCLI

## Código fuente

| Componente | Procedencia y licencia |
| --- | --- |
| TUI y aplicación integrada | La TUI procede de lazycider de stiffis, revisión `d647be2fbd14a3f408dbbce8a2a7080e2d79e559`. El proyecto integrado se distribuye bajo GNU GPL versión 3. [lazycider](https://github.com/stiffis/lazycider) · [GNU GPL v3](../LICENSE). |
| Controlador de MusicKit | `engine/upstream/musicKitHook.js` adapta el archivo `assets/musicKitHook.js` de Sidra 1.3.3, proyecto de Martin Wimpress y sus colaboradores. Las adaptaciones de diciembre de 2026 incluyen la cola paginada y el control por aparición de canción. Al redistribuir una copia de este archivo, incluye el texto o el enlace de su licencia Blue Oak 1.0.0. [Revisión de Sidra](https://github.com/wimpysworld/sidra/tree/1ac2692ec35e086b2e705915e9eac5d0d596478c) · [Licencia incluida](../engine/upstream/LICENSE). |
| Dependencias de Go | Go descarga las versiones fijadas en `go.mod` y comprueba los módulos con `go.sum`. La compilación nativa revisada para Linux x86_64 usa 19 módulos externos. Sus licencias principales son MIT para 17 módulos, BSD de dos cláusulas para `github.com/godbus/dbus/v5` y BSD de tres cláusulas para `golang.org/x/sys`. Este último incluye además un archivo `PATENTS`. [Módulos del proyecto](../go.mod). |

## Apple Music y las letras

La aplicación carga el reproductor de `music.apple.com` en Electron. Usa un controlador en esa página para acceder a la instancia de MusicKit y solicita las letras sincronizadas y sus traducciones mediante las relaciones `syllable-lyrics` y `lyrics`. La licencia del repositorio cubre el código. Las portadas, grabaciones, letras y traducciones comerciales requieren derechos de sus respectivos titulares para redistribuirlas. Para ilustrar el proyecto se pueden usar la biblioteca simulada de las pruebas y material propio.

Apple establece condiciones sobre el software que accede al servicio, el uso de MusicKit JS y la presentación de contenido musical. Está pendiente confirmar que la integración con el reproductor web y la presentación de letras en la terminal están amparadas por esas condiciones. La cuenta del usuario autentica la reproducción. Para distribuir el cliente a terceros, conviene validar estos dos usos con Apple o sustituirlos por funciones expresamente documentadas para desarrolladores. [Condiciones de los servicios de Apple en Perú, sección F](https://www.apple.com/legal/internet-services/itunes/pe/terms.html) · [Acuerdo de desarrolladores, apartado MusicKit](https://developer.apple.com/support/terms/apple-developer-program-license-agreement/) · [MusicKit para desarrolladores](https://developer.apple.com/musickit/).

## Distribución de binarios

El script de compilación descarga Electron de castLabs y verifica el SHA-256 de la arquitectura elegida. El runtime queda en `build/`, fuera del código versionado. Su distribución incluye `LICENSE` y `LICENSES.chromium.html`. Widevine tiene condiciones de licencia propias. Antes de ofrecer un AppImage, un ejecutable o un paquete que incluya el runtime, revisa los componentes exactos que contendrá, sus avisos de terceros y los permisos de distribución de Widevine. [Electron de castLabs](https://github.com/castlabs/electron-releases) · [Licencias de Widevine](https://developers.google.com/widevine/drm/overview).

Si publicas el módulo nativo compilado, ofrece el código fuente correspondiente a esa compilación y sus scripts de construcción conforme a la sección 6 de la GPL. Incluye los avisos aplicables al código incorporado, también los del runtime de Go y de las dependencias efectivamente enlazadas para esa plataforma. [GNU GPL v3, sección 6](https://gcc.gnu.org/onlinedocs/libstdc++/manual/appendix_gpl.html).
