# Acceso remoto, HTTPS y configuración de primer arranque

**Idioma:** [English](https.md) | [Español](https.es.md)

NOFX sirve HTTP sin cifrar. Sobre HTTP sin cifrar, tu contraseña de inicio de sesión, el token de sesión y las claves API del exchange son legibles por cualquiera en la ruta de red. Por ello, todos los archivos Compose publican la interfaz web y la API solo en `127.0.0.1`. Elige una de las dos opciones siguientes para el acceso remoto; no publiques los puertos 3000 u 8080 en una interfaz pública.

## Opción 1: túnel SSH (no necesita dominio)

```bash
ssh -N -L 3000:127.0.0.1:3000 user@your-server
```

Después abre `http://127.0.0.1:3000` en tu propia máquina. El tráfico va cifrado por SSH.

## Opción 2: HTTPS con certificados automáticos

Necesitas un dominio cuyo DNS apunte al servidor, y que los puertos 80 y 443 sean accesibles desde internet.

```bash
echo "NOFX_DOMAIN=nofx.example.com" >> .env
echo "CORS_ALLOWED_ORIGINS=https://nofx.example.com" >> .env
docker compose -f docker-compose.prod.yml -f docker-compose.https.yml up -d
```

`docker-compose.https.yml` añade un contenedor Caddy que obtiene y renueva un certificado de Let's Encrypt y reenvía al frontend de NOFX por la red interna de Compose. Mantén `NOFX_BIND_ADDRESS=127.0.0.1`.

Si usas tu propio proxy inverso, termina TLS allí y reenvía a `127.0.0.1:3000`. Deja `NOFX_TRUSTED_PROXIES` vacío a menos que tu proxy se conecte directamente al contenedor de la API, y nunca incluyas una red desde la que puedan conectarse clientes no confiables.

`TRANSPORT_ENCRYPTION` cifra solo campos seleccionados de claves API. No protege contraseñas ni tokens de sesión, y no sustituye a HTTPS.

## Token de configuración del primer arranque

Quien cree la primera cuenta es dueño de la instancia. Crearla requiere un token de configuración, de modo que alcanzar el puerto no basta para reclamar una instancia nueva.

- De forma predeterminada, el servidor genera un token aleatorio al arrancar y lo imprime en su registro mientras no exista ninguna cuenta:

  ```bash
  docker compose logs nofx | grep "Setup token"
  ```

  `install.sh` lo imprime al final de la instalación. Un binario nativo lo imprime en la consola.
- Para elegir el tuyo, establece `NOFX_SETUP_TOKEN` (16 caracteres o más) antes del primer arranque. Úsalo en plataformas como Railway, donde configuras las variables antes de desplegar.

Introduce el token en la página de registro junto con tu correo electrónico y contraseña. El token se ignora una vez que existe una cuenta. Un token generado cambia en cada reinicio hasta entonces.

## Limitación de intentos de inicio de sesión

Los intentos de inicio de sesión se limitan por dirección de origen, y los intentos fallidos también se limitan por cuenta en todas las direcciones: tras 10 intentos fallidos, un intento adicional por minuto. Si quedas bloqueado, espera un minuto o restablece la contraseña en el host con `nofx reset-password`.
