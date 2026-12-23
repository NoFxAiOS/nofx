<p align="center">
  <img src="docs/assets/nofx-banner.svg" alt="nofx — Inteligencia que opera. Un sistema de trading abierto que tú mismo ejecutas." width="100%"/>
</p>

<p align="center">
  <a href="#frontier">Frontier</a> ·
  <a href="#run-locally">Comenzar</a> ·
  <a href="#documentation">Documentación</a> ·
  <a href="#community">Comunidad</a>
</p>

<p align="center">
  <a href="https://github.com/NoFxAiOS/nofx/stargazers"><img src="https://img.shields.io/github/stars/NoFxAiOS/nofx?style=flat&labelColor=192434&color=295BE8" alt="GitHub stars"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-295BE8?style=flat&labelColor=192434" alt="License: AGPL-3.0"></a>
  <a href="https://t.me/nofx_dev_community"><img src="https://img.shields.io/badge/telegram-community-295BE8?style=flat&labelColor=192434&logo=telegram&logoColor=white" alt="Telegram community"></a>
</p>

<p align="center">
  <strong>Español</strong> ·
  <a href="docs/i18n/zh-CN/README.md">中文</a> ·
  <a href="docs/i18n/ja/README.md">日本語</a> ·
  <a href="docs/i18n/ko/README.md">한국어</a> ·
  <a href="docs/i18n/ru/README.md">Русский</a> ·
  <a href="docs/i18n/uk/README.md">Українська</a> ·
  <a href="docs/i18n/vi/README.md">Tiếng Việt</a>
</p>

NOFX es un sistema de trading open-source que ejecutas en tu propia máquina. Usa **Frontier** para trabajar un trade con IA, comparar entradas en un gráfico y aprobar la orden tú mismo. Usa **Autopilot** para ejecutar una estrategia de forma continua. Ambos usan tus modelos configurados y tus cuentas de exchange.

Construido con [Vergex](https://vergex.trade). Acceso a IA y datos a través de [Claw402](https://claw402.ai).

## Ejecutar localmente

**Instalación de una línea — Linux / macOS**

Instala y arranca Docker con Compose, luego ejecuta:

```bash
curl -fsSL https://raw.githubusercontent.com/NoFxAiOS/nofx/main/install.sh | bash
```

Abre **http://127.0.0.1:3000** en tu navegador de escritorio.

El installer genera las claves de entorno faltantes y arranca NOFX con imágenes Docker publicadas. No necesitas Go ni Node.js. Continúa con [tu primera sesión](#your-first-session), o mira [builds desde fuente y otras opciones](#source-builds-and-other-options).

## Frontier

Un gráfico, una conversación y un trade que puedes inspeccionar antes de enviarla.

1. **Elige un mercado.** Explora instrumentos de mayor volumen, busca símbolos nativos del exchange o usa la lista Binance AI500. Los mercados ligados a acciones aparecen donde el venue lo soporta.
2. **Compara formas de entrar.** Pide planes market, limit, ladder ponderado y TWAP. Ve precios de entrada, stop loss, objetivos, apalancamiento, valor de posición y margen estimado juntos.
3. **Revisa y opera.** Selecciona un plan para enfocar el gráfico. Revisa la cuenta actual y los detalles de la orden, luego aprueba explícitamente la ejecución.
4. **Gestiona la posición.** Revisa posiciones live y órdenes del exchange bajo el gráfico, con controles para entradas manuales y cierre de posiciones.

Frontier soporta **perpetuales USDT de Binance, Hyperliquid, OKX y Bitget**. Puedes explorar mercados públicos antes de conectar una cuenta de ejecución; operar requiere una cuenta coincidente. Generar un plan no envía una orden.

| Entrada | Cómo funciona |
| :---- | :----------- |
| **Market** | Entra al precio de mercado disponible tras la aprobación; la entrada mostrada es una estimación. |
| **Limit** | Envía una entrada a un precio elegido. |
| **Ladder** | Divide la posición en niveles de precio ponderados. |
| **TWAP** | Libera una secuencia finita de órdenes en el tiempo, dentro de los límites de precio aprobados. |

Las órdenes limit y las slice programadas pueden quedar sin llenar. [Detalles de ejecución y recuperación](docs/features/trade-planning.md).

## Autopilot

Para estrategias que quieres ejecutar continuamente, configura un trader con modelo, cuenta de exchange y estrategia. Autopilot lee el mercado, toma decisiones y enruta órdenes por el runtime de exchange de NOFX. El Dashboard muestra posiciones, performance y histórico de decisiones.

**Frontier requiere aprobación para cada trade. Autopilot puede enviar trades mientras está corriendo.** Iniciar o detener Autopilot es una acción separada.

| Workspace | Qué haces allí |
| :-------- | :---------------- |
| **Config** | Conecta modelos, financia el wallet de IA y gestiona cuentas de trading. |
| **Frontier** | Explora mercados, compara planes de entrada y ordena revisadas. |
| **Dashboard** | Sigue tus traders en ejecución, posiciones e histórico de decisiones. |
| **Strategy** | Configura selección de mercado, indicadores, sizing e instrucciones de trading. |
| **Leaderboard** | Compara performance de traders publicados. |

## Tu primera sesión

1. **Crea tu cuenta local.** Inicia sesión en la instancia que acabas de arrancar.
2. **Configura la IA en Config.** Elige un modelo. Con Claw402, crea o importa un wallet de comisiones de IA, guarda su clave privada y financia su dirección con **USDC en Base**. Este saldo paga peticiones de modelo y datos de pago.
3. **Añade una cuenta de trading.** Conecta el exchange que quieras usar. Revisa su equity y saldo disponible. Los fondos de trading quedan separados de tu wallet de comisiones.
4. **Abre Frontier.** Selecciona exchange, cuenta y mercado. Genera planes, compáralos en el gráfico y revisa una orden cuando estés listo.

Para trading continuo, configura y arranca Autopilot por separado.

### Actualizar una instalación basada en installer

Tras detener traders Autopilot activos y revisar cualquier ejecución Frontier en curso, ejecuta estos comandos desde tu directorio de instalación (por defecto `~/nofx`):

```bash
docker compose pull
docker compose up -d
```

Mantén `.env` y el directorio `data/` al actualizar; contienen configuración, material de cifrado y estado de aplicación guardado.

Tras reiniciar, revisa posiciones y órdenes en el exchange y reconcilia cualquier ejecución marcada como que requieren atención antes de enviarla otro trade. Detener un proceso no cierra sus posiciones.

## Builds desde fuente y otras opciones

<details>
<summary>Desarrolladores: construir y actualizar desde fuente</summary>

Usa esta opción al desarrollar NOFX o probar cambios de fuente antes de que las imágenes publicadas se actualicen. Instala Git y Docker con Compose, y arranca Docker:

```bash
git clone --recurse-submodules https://github.com/NoFxAiOS/nofx.git
cd nofx
./start.sh start --build
```

El script de arranque crea `.env` cuando hace falta y genera claves de cifrado faltantes. Si clonaste sin submodules, ejecuta `git submodule update --init web/vendor/charting` antes de construir. Los assets de gráfico de TradingView siguen su licencia aplicable; mira [notas de integración de gráfico](docs/features/trade-planning.md#harness-chart-and-plugins).

Para actualizar una instalación de fuente, detén traders Autopilot activos y revisa la ejecución Frontier en curso, luego:

```bash
git pull --ff-only
git submodule update --init web/vendor/charting
./start.sh start --build
```

</details>

<details>
<summary>Windows, Railway y despliegues remotos</summary>

**Windows**

Usa Docker Desktop y un entorno Bash como WSL2, luego ejecuta el installer de una línea de arriba.

**Railway**

[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/deploy/nofx?referralCode=nofx)

**Despliegues remotos**

Todas las configuraciones Compose (fuente, producción y estable) vinculan frontend y API a y la API a `127.0.0.1` por defecto. Para acceso remoto, usa un túnel SSH (`ssh -N -L 3000:127.0.0.1:3000 user@your-server`, luego abre `http://127.0.0.1:3000`) o un reverse proxy HTTPS autenticado. Para HTTPS con certificados automáticos, añade el overlay `docker-compose.https.yml` (mira [Acceso remoto, HTTPS y setup first-run](docs/getting-started/https.md)). Crear la primera cuenta (owner) requiere el token de setup impreso en el log del servidor (`docker compose logs nofx | grep "Setup token"`) o el `NOFX_SETUP_TOKEN` que configuraste, así una instancia no puede reclamarse solo alcanzándola.

El servidor Go nativo también usa `127.0.0.1` por defecto (`NOFX_API_BIND_ADDRESS`). Docker escucha explícitamente en su interfaz interna para que el proxy del frontend lo alcance; `NOFX_BIND_ADDRESS` controla independientemente los puertos publicados en el host.

**Aviso de actualización:** los puertos publicados antes pueden volverse loopback-only cuando los contenedores se recrean con la nueva configuración Compose. Prepara tu túnel/proxy HTTPS primero; no restaures HTTP público en claro solo para que la URL vieja funcione. `NOFX_BIND_ADDRESS` es un override explícito para despliegues de red asegurados. TLS debe cubrir el tráfico browser-proxy; el cifrado de campos de aplicación (`TRANSPORT_ENCRYPTION`) no protege contraseñas de login ni tokens bearer y no sustituye a HTTPS.

Los headers de IP de cliente reenviados se ignoran por defecto. Si usas reverse proxy, configura `NOFX_TRUSTED_PROXIES` solo a sus IPs/CIDRs exactos, y deja que el proxy sobrescriba o añada correctamente la dirección real del cliente. Nunca confíes en `0.0.0.0/0`, `::/0`, o una red que contenga clientes no confiables. Sin este ajuste, los usuarios tras el proxy comparten el throttle de login; la autenticación sigue funcionando. Los cambios de contraseña (incluidos resets CLI) invalidan sesiones existentes; inicia sesión de nuevo después. Las revocaciones de logout se guardan en la base de datos y sobreviven reinicios.

Esta actualización de seguridad requiere un login web nuevo una vez: los tokens viejos sin IDs de sesión únicos se rechazan, evitando que los viejos registros de logout en memoria se pierdan y las sesiones revivan al reiniciar. Cuentas, contraseñas y registros de trading se preservan.

</details>

<details>
<summary>Desarrollo sin Docker</summary>

Usa la versión Go especificada en [go.mod](go.mod), Node.js 24 como usa el build Docker del frontend, y TA-Lib. Inicializa el submodule de charting antes de arrancar el frontend. Configura el entorno usando [.env.example](.env.example).

```bash
# Backend
go build -o nofx .
./nofx

# Frontend, en un segundo terminal
cd web
npm ci
npm run dev
```

</details>

## Modelos y datos

Frontier y Autopilot reusan modelos configurados en NOFX. [Claw402](https://claw402.ai) provee acceso a múltiples modelos con uso liquidado en USDC en Base; elige el modelo en Config y cámbialo en el workspace.

Los precios y velas del exchange vienen del venue elegido. AI500 y las analíticas de holders soportadas usan rutas Claw402 de pago. La disponibilidad de datos depende del mercado y proveedor: un dataset de holders de Hyperliquid no sustituye datos de Binance, OKX o Bitget. El stream de actividad muestra lecturas de datos y progreso de planificación.

Comisiones de IA, comisiones de datos de pago y fondos de trading del exchange son separados. Las peticiones de modelo pueden puede generar cargos aunque no se se ejecute un trade.

## Exchanges

Frontier expone actualmente Binance, Hyperliquid, OKX y Bitget. El runtime NOFX más amplio incluye también Bybit, Gate, KuCoin, Aster y Lighter. Los productos disponibles, tipos de orden y permisos de cuenta dependen del exchange.

Los enlaces abajo son enlaces de registro de partners que apoyan el desarrollo. Las ofertas de fee las fija cada exchange.

| Exchange | Estado | Enlace de partner |
| :---- | :----: | :---- |
| <img src="web/public/exchange-icons/binance.jpg" width="20" height="20" style="vertical-align: middle;"/> **Binance** | ✅ | [Registrarse](https://www.binance.com/join?ref=NOFXENG) |
| <img src="web/public/exchange-icons/bybit.png" width="20" height="20" style="vertical-align: middle;"/> **Bybit** | ✅ | [Registrarse](https://partner.bybit.com/b/83856) |
| <img src="web/public/exchange-icons/okx.svg" width="20" height="20" style="vertical-align: middle;"/> **OKX** | ✅ | [Registrarse](https://www.okx.com/join/1865360) |
| <img src="web/public/exchange-icons/hyperliquid.png" width="20" height="20" style="vertical-align: middle;"/> **Hyperliquid** | ✅ | [Registrarse](https://app.hyperliquid.xyz/join/AITRADING) |
| <img src="web/public/exchange-icons/bitget.svg" width="20" height="20" style="vertical-align: middle;"/> **Bitget** | ✅ | [Registrarse](https://www.bitget.com/referral/register?from=referral&clacCode=c8a43172) |
| <img src="web/public/exchange-icons/kucoin.svg" width="20" height="20" style="vertical-align: middle;"/> **KuCoin** | ✅ | [Registrarse](https://www.kucoin.com/r/broker/CXEV7XKK) |
| <img src="web/public/exchange-icons/gate.svg" width="20" height="20" style="vertical-align: middle;"/> **Gate** | ✅ | [Registrarse](https://www.gatenode.xyz/share/VQBGUAxY) |
| <img src="web/public/exchange-icons/aster.svg" width="20" height="20" style="vertical-align: middle;"/> **Aster** | ✅ | [Registrarse](https://www.asterdex.com/en/referral/fdfc0e) |
| <img src="web/public/exchange-icons/lighter.png" width="20" height="20" style="vertical-align: middle;"/> **Lighter** | ✅ | [Registrarse](https://app.lighter.xyz/?referral=68151432) |

## Cómo funciona la ejecución

Los planes y decisiones de estrategia usan los adapters de exchange NOFX existentes. El modelo no recibe claves privadas del wallet ni credenciales del exchange en su prompt.

- **Órdenes revisables.** Frontier muestra cuenta, sizing, entrada y salida antes de la aprobación. Autopilot sigue su estrategia configurada y límites del runtime.
- **Sizing consciente de cuenta.** Frontier usa el apalancamiento seleccionado y el margen disponible actual, con costes de ejecución reservados. Cantidad, tick size y límites del venue siguen aplicando.
- **Salidas lado exchange.** El runtime ordena stop-loss y take-profit soportadas a medida que se observan fills. Entrada y protección no son atómicas; inspecciona el exchange si la protección falla.
- **Reconciliación de órdenes.** Resultados de envío inciertos se comprueban contra el exchange en vez de reenviarse a ciegas. Ejecuciones no resueltas pueden pausar más entradas.
- **Configuración local.** Las credenciales del exchange se guardan cifradas por el servidor NOFX. Tu instalación también contiene material de firma, así protege sus archivos y backups.

## Arquitectura

```text
Navegador de escritorio
  Frontier · Config · Dashboard · Strategy
                    │
                NOFX API
                    │
       ┌────────────┴────────────┐
  Planificación Frontier    Autopilot
  Revisión y aprobación     Loop de estrategia
       └────────────┬────────────┘
              Ejecución compartida
              Adapters de exchange
                    │
             Tus cuentas de trading

Modelos y datos de pago: clientes de proveedor NOFX · Claw402
Almacenamiento: configuración local, planes y registros de ejecución
```

<details>
<summary>Recorrido de interfaz anterior</summary>

Este video muestra una versión anterior de la interfaz. La navegación y el diseño visual han cambiado desde entonces.

https://github.com/user-attachments/assets/3310f495-14c5-4586-a1cc-3d32e44aa505

</details>

## Assets de marca

- [Logo mark — SVG](web/public/icons/nofx-flow.svg)
- [Avatar GitHub — PNG, 512 × 512](web/public/brand/nofx-avatar-512.png)
- [Avatar GitHub — fuente SVG](web/public/brand/nofx-avatar.svg)
- [Banner README — SVG](docs/assets/nofx-banner.svg)

## Documentación

| Guía | Contenidos |
| :---- | :------- |
| [Frontier](docs/features/trade-planning.md) | Planificación, ejecución live, datos y recuperación |
| [Getting started](docs/getting-started/README.md) | Despliegue y guías de API de exchange |
| [Arquitectura](docs/architecture/README.md) | Diseño de sistema e índice de módulos |
| [Módulo de estrategia](docs/architecture/STRATEGY_MODULE.md) | Selección de coins, prompts de IA y ejecución |
| [FAQ](docs/guides/faq.en.md) | Preguntas comunes |
| [Troubleshooting](docs/guides/TROUBLESHOOTING.md) | Diagnóstico de problemas comunes |

## Comunidad

[Telegram](https://t.me/nofx_dev_community) · [Twitter/X](https://x.com/vergex_ai) · [Issues](https://github.com/NoFxAiOS/nofx/issues) · [vergex.trade](https://vergex.trade) · [Dashboard live](https://vergex.trade/explore)

## Contribuir

Código, documentación, traducciones y reportes de bugs son bienvenidos — mira la [Guía de Contribución](CONTRIBUTING.md), el [Código de Conducta](CODE_OF_CONDUCT.md) y la [Política de Seguridad](SECURITY.md).

NOFX rastrea contribuciones significativas e tiene la intención de premiar a contribuidores a medida que el ecosistema crece. Los issues prioritarios llevan mayor peso.

| Contribución | Peso |
| :---------------- | :----: |
| PRs de Issue fijado | ★★★★★★ |
| Código (PRs mergeados) | ★★★★★ |
| Bug fixes | ★★★★ |
| Ideas de feature | ★★★ |
| Reportes de bugs | ★★ |
| Documentación | ★★ |

<a href="https://github.com/NoFxAiOS/nofx/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=NoFxAiOS/nofx" alt="Contributors"/>
</a>

## Sponsors

<a href="https://github.com/pjl914335852-ux"><img src="https://github.com/pjl914335852-ux.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cat9999aaa"><img src="https://github.com/cat9999aaa.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/1733055465"><img src="https://github.com/1733055465.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/kolal2020"><img src="https://github.com/kolal2020.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/CyberFFarm"><img src="https://github.com/CyberFFarm.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/vip3001003"><img src="https://github.com/vip3001003.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/mrtluh"><img src="https://github.com/mrtluh.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cpcp1117-source"><img src="https://github.com/cpcp1117-source.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/match-007"><img src="https://github.com/match-007.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/leiwuhen1715"><img src="https://github.com/leiwuhen1715.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/SHAOXIA1991"><img src="https://github.com/SHAOXIA1991.png" width="50" height="50" style="border-radius:50%"/></a>

[Conviértete en sponsor](https://github.com/sponsors/NoFxAiOS)

<br/>

Si NOFX te resulta útil, una estrella ayuda a otros traders a encontrarlo.

[![Star History Chart](https://star-history.dera.page/svg?repos=NoFxAiOS/nofx&type=Date)](https://star-history.dera.page/#NoFxAiOS/nofx&Date)

## Licencia

[AGPL-3.0](LICENSE)

<sub>El trading automático implica riesgo sustancial. Las estrategias guiadas por IA son experimentales y pueden perder dinero. Dimensiona posiciones apropiadamente, entiende cada venue, y nunca operes fondos que no puedas permitirte perder. Disclaimer completo en [DISCLAIMER.md](DISCLAIMER.md).</sub>