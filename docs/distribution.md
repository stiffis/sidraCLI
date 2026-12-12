# Distributing sidraCLI

## Source code

| Component | Origin and license |
| --- | --- |
| Terminal interface and integrated application | The interface comes from [lazycider](https://github.com/stiffis/lazycider) by stiffis, revision `d647be2fbd14a3f408dbbce8a2a7080e2d79e559`. The integrated project is distributed under the [GNU GPL version 3](../LICENSE). |
| MusicKit controller | [`engine/upstream/musicKitHook.js`](../engine/upstream/musicKitHook.js) adapts `assets/musicKitHook.js` from [Sidra 1.3.3](https://github.com/wimpysworld/sidra/tree/1ac2692ec35e086b2e705915e9eac5d0d596478c) by Martin Wimpress and contributors. The December 2026 changes add queue pagination and distinguish individual occurrences of the same song. Include the text of the [Blue Oak Model License 1.0.0](../engine/upstream/LICENSE) or a link to it when redistributing copies of this file. |
| Go dependencies | Go downloads the versions in [`go.mod`](../go.mod) and verifies them against [`go.sum`](../go.sum). The reviewed Linux x86_64 native build uses 19 external modules. The main licenses are MIT for 17 modules, BSD 2-Clause for `github.com/godbus/dbus/v5`, and BSD 3-Clause for `golang.org/x/sys`. The latter also includes a `PATENTS` file. |

## Apple Music and lyrics

sidraCLI loads the `music.apple.com` player in Electron. A controller in that page communicates with MusicKit and requests synchronized lyrics and translations through the `syllable-lyrics` and `lyrics` relationships.

The repository license covers the code. Album artwork, recordings, lyrics, and translations have their own rights holders. Check permissions before redistributing that content, including in screenshots. For demonstrations, you can use the simulated library from the tests and material you own.

Apple sets terms for software that accesses the service, uses MusicKit JS, or displays music content. Whether those terms cover this web player integration and the display of lyrics in a terminal remains unconfirmed. The user signs in to authorize playback. Before distributing the client to others, check these uses with Apple or use features documented for developers. See [Apple Media Services Terms and Conditions for Peru, section F](https://www.apple.com/legal/internet-services/itunes/pe/terms.html), the [MusicKit provisions of the Apple Developer Program License Agreement](https://developer.apple.com/support/terms/apple-developer-program-license-agreement/), and the [MusicKit developer overview](https://developer.apple.com/musickit/).

## Binary packages

The build script downloads Electron from castLabs and verifies the SHA-256 checksum for the selected architecture. The runtime stays in the ignored `build/` directory. Its distribution includes `LICENSE` and `LICENSES.chromium.html`. Widevine has separate licensing terms. Before shipping an AppImage, executable, or package containing the runtime, review the bundled components, their third-party notices, and permission to redistribute Widevine. See [castLabs Electron](https://github.com/castlabs/electron-releases) and [Widevine licensing](https://developers.google.com/widevine/drm/overview).

When distributing the compiled native module, provide the corresponding source code and build scripts in accordance with [section 6 of the GNU GPL version 3](../LICENSE). Include the applicable notices for incorporated code, including the Go runtime and the dependencies linked into the build for the target platform.
