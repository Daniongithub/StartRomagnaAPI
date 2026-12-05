# StartRomagnaAPI

Backend in Go che elabora i feed GTFS e GTFS-RT ufficiali di START Romagna.

Go backend parsing official GTFS and GTFS-RT streams from START Romagna.

Funzionamento live: <https://ertpl.pages.dev/start_menu/start>

Live operation: <https://ertpl.pages.dev/start_menu/start>

Progetto utilizzato per [Daniongithub/ER-TPL](https://github.com/Daniongithub/ER-TPL).

Project used for [Daniongithub/ER-TPL](https://github.com/Daniongithub/ER-TPL).

## Informazioni - Notice

Il progetto cerca di rendere facile la gestione dei feed GTFS e GTFS-RT forniti da START Romagna.
Per accedere ai feed ufficiali, chiedi a START Romagna l'indirizzo FTP e le credenziali.
Il progetto non può essere riutilizzato per altri scopi, siccome il codice è troppo specifico, sarebbe impossibile riusarlo.

> [!IMPORTANT]
> I bacini sono: FC - RA - RN. Provincie di Forlì-Cesena, Ravenna e Rimini.

---

This project tries to simplify the management of GTFS and GTFS-RT feeds given by START Romagna.
To access the official feeds, ask START Romagna for the FTP address and credentials.
This project can't be reutilised, because the code is too specific, it'd be impossible to use it elsewhere.

> [!IMPORTANT]
> The basins are: FC - RA - RN. Provinces of Forlì-Cesena, Ravenna and Rimini in Italy.

## Endpoint - Endpoints

- `GET /health` -> Stato del database in JSON; HTTP 500 se la verifica fallisce. | Database status in JSON; HTTP 500 when the check fails.
- `GET /rss/feed` -> Feed RSS di Infobus Start, in formato JSON. | Infobus Start RSS Feed, in JSON format.
- `GET /arrivals/{stopcode}` -> Bus previsti in arrivo per la fermata specificata. | Returns the list of buses predicted to be arriving in the specified bus stop.
- `GET /busesinservice` -> Tutti i bus in servizio di START, in tempo reale, con informazioni sui mezzi. | Returns all the buses currently in service, with some vehicle information.
- `GET /nextstops/{tripid}` -> Ritorna le prossime fermate di una corsa in svolgimento. | Returns the next stops of an ongoing trip.
- `GET /timetable/{basin}/{routeid}/{directionid}/{date}` -> Restituisce le corse della linea nella data richiesta e la lista globale dei passaggi in fermata. La direzione è `0` o `1` e la data è nel formato `YYYY-MM-DD`. | Returns the route's trips on the requested date and the global list of stop passages. The direction is `0` or `1`, and the date uses `YYYY-MM-DD`.
- `GET /vehiclepositions` -> Tutte le posizioni dei veicoli in tempo reale. | All vehicles' positions.
- `GET /vehiclepositions/{basin}` -> `/vehiclepositions` di un solo bacino. | `/vehiclepositions` of a single basin.
- `GET /vehicleposition/{vehicleid}` -> `/vehiclepositions` di un solo veicolo. | `/vehiclepositions` of a single vehicle.
- `GET /shape/{basin}/{shapeId}` -> Shape del percorso, dato il bacino e l'id univoco. | Shape of the trip, given the basin and its unique id.
- `GET /shapeslist/{basin}/{routeId}` -> Lista di shape_id dato il bacino e il route_id. | List of all shape_id given the basin and route_id.
- `GET /shapeslist/{basin}/{routeId}` -> Lista di tutte le fermate dello shape_id dato. | List of all stops in the desired shape_id.
- `GET /vehicleinfo/{vehicle}` -> Informazioni su un singolo veicolo. | Returns information about a single vehicle.
- `GET /stopsinfo/{basin}/{stopcode}` -> Ritorna tutte le linee che passano in una fermata, dato il bacino ed il codice fermata. | Returns all the lines that stop in the specified bus stop, given the basin and its id.
- `GET /announcements` -> Annunci | Announcements
- `GET /events` -> Stream SSE delle importazioni realtime completate. | SSE stream of completed realtime imports.
- `GET /static/info` -> Range di date in cui sono validi i dati del GTFS statico. | Date range where static GTFS data is valid.
- `GET /static/jsoninfo` -> Stesso di prima ma in formato JSON. | Same as before but in JSON format.
- `GET /static/trips/{basin}` -> Lista di tutti i trip di un bacino. | Returns the list of all the trips of a basin.
- `GET /static/routes/{basin}` -> Lista di tutte le linee di un bacino. | Returns the list of all the routes of a basin.
- `GET /static/shapes/{basin}` -> Lista di tutte le shape di un bacino. | Returns the list of all the shapes of a basin.
- `GET /static/stops/{basin}` -> Lista di tutte le fermate di un bacino. | Returns the list of all the bus stops of a basin.
- `/panel/announcements/` -> Pannello annunci protetto da OIDC, disponibile con `ENABLE_AUTH=true`. | OIDC-protected announcements panel, available when `ENABLE_AUTH=true`.
- `GET /api/announcements` -> Alias pubblico di `GET /announcements`. | Public alias for `GET /announcements`.

La risposta del timetable è un oggetto con `stops` e `trips`. L'array delle corse, prima al livello principale, è ora disponibile in `trips`.

`stops` contiene ogni passaggio di ogni corsa restituita, comprese le fermate visitate più volte e quelle condivise tra corse diverse. Ogni voce include `stop_name`, `stop_code`, `stop_id`, `trip_id`, `stop_sequence`, `arrival_time` e `departure_time`. L'ordinamento segue `stop_sequence`, poi l'orario di arrivo, incluse le ore GTFS oltre le 24:00, e infine `trip_id` a parità di orario. Le fermate con `is_dummy = true` sono escluse sia dalla lista globale sia da `stop_times` di ogni corsa. Le liste vuote sono restituite come `[]`.

The timetable response is an object with `stops` and `trips`. The previous top-level trip array is now available under `trips`.

`stops` contains every passage of every returned trip, including repeated visits and stops shared by different trips. Each entry includes `stop_name`, `stop_code`, `stop_id`, `trip_id`, `stop_sequence`, `arrival_time` and `departure_time`. Entries are sorted by `stop_sequence`, then arrival time (including GTFS hours above 24:00), then `trip_id` for ties. Stops marked `is_dummy = true` are excluded from both the global list and each trip's `stop_times`. Empty lists are returned as `[]`.

## Note sul funzionamento - Notes on operation

Trip update e posizioni vengono aggiornati ogni 15 secondi; gli alert ogni minuto. Alle 04:00 si aggiorna il GTFS statico. Lo scheduler usa il fuso `Europe/Rome`.

Usiamo un singolo database MariaDB, con 3 DB dentro: `start_gtfs_static`, `start_gtfs_rt` e `ertpl_mezzi` (il DB con tutte le informazioni sui veicoli).
Chiedici gli schemas, se servono.

Trip updates and vehicle positions refresh every 15 seconds; alerts refresh every minute. Static GTFS refreshes at 04:00. The scheduler uses the `Europe/Rome` timezone.

We use a single MariaDB database, with 3 DB inside: `start_gtfs_static`, `start_gtfs_rt` and `ertpl_mezzi` (our vehicles information DB).
Ask us the schemas, if needed.

Gli import statici aggiornano ogni bacino in una transazione separata. Se un download, la validazione o una scrittura falliscono, il bacino interessato conserva i dati precedenti e l'importazione prosegue con gli altri bacini. Un lock MariaDB evita aggiornamenti statici concorrenti sullo stesso database. Le tabelle devono usare un motore transazionale, come InnoDB. Le notifiche SSE vengono emesse dopo il commit. L'RSS continua a essere scaricato direttamente dal sito.

Static imports update each basin in a separate transaction. If a download, validation or database write fails, the affected basin keeps its existing data and the import continues with the other basins. A MariaDB lock prevents concurrent static updates on the same database. Tables must use a transactional storage engine such as InnoDB. SSE notifications are emitted after the commit. The RSS feed is still fetched directly from the website.

Tutte le risposte includono `Access-Control-Allow-Origin: *`, comprese le risposte di errore e quelle alle richieste OPTIONS. È consentita qualsiasi origine.

All responses include `Access-Control-Allow-Origin: *`, including errors and OPTIONS responses. No origin allowlist is required.

## Avvio da riga di comando - Command-line execution

```bash
go build -o startromagnaapi .
./startromagnaapi
```

Eseguire il comando dalla directory che contiene `.env`.

Run the command from the directory containing `.env`.

### Aggiornamento manuale del GTFS statico - Manual static GTFS update

Esegui il comando seguente dalla stessa directory su un host con `IS_PRIMARY=true`.

Run the following command from the same directory on a host with `IS_PRIMARY=true`.

```bash
./startromagnaapi update-static-gtfs
```

Il comando esegue lo stesso import delle 04:00 e poi termina. Apre solo il database statico. Il lock MariaDB condiviso con l'API evita scritture concorrenti. Se un import è già in corso, il comando termina subito con codice `1`. Lo stesso codice segnala un host secondario o un import fallito, anche parzialmente. Il codice `0` indica che tutti e tre i bacini sono stati aggiornati.

The command runs the same import as the 04:00 job and then exits. It connects only to the static database. A MariaDB lock shared with the API prevents concurrent writes. If an import is already running, the command exits immediately with code `1`. The same code indicates a secondary host or a failed import, including a partial failure. Exit code `0` means all three basins were updated.

Con Telegram attivo, il comando invia una conferma a import completato oppure un avviso con il riepilogo degli errori di import.

With Telegram enabled, the command sends a confirmation when the import succeeds or an alert summarizing import errors.

Per systemd, usa l'unità [`startromagnaapi-static-update.service`](deploy/systemd/startromagnaapi-static-update.service). Adatta `User`, `WorkingDirectory` e il percorso del binario a quelli del servizio API. Se il servizio imposta variabili tramite `Environment` o `EnvironmentFile`, riporta le stesse impostazioni nell'unità one-shot.

For systemd, use the [`startromagnaapi-static-update.service`](deploy/systemd/startromagnaapi-static-update.service) unit. Set `User`, `WorkingDirectory` and the binary path to match the API service. If that service sets variables through `Environment` or `EnvironmentFile`, copy those settings into the oneshot unit.

```bash
sudo install -m 644 deploy/systemd/startromagnaapi-static-update.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl start startromagnaapi-static-update.service
sudo journalctl -u startromagnaapi-static-update.service -n 50
```

`systemctl start` attende l'esito dell'import. Il servizio API continua a funzionare durante l'aggiornamento.

`systemctl start` waits for the import to finish. The API service stays running during the update.

## Configurazione ENV - Environment configuration

```env
# Indirizzo FTP nel formato host:porta / FTP address in host:port format
START_GTFS_FTP=
FTP_USERNAME=
FTP_PASSWORD=

# Configurazione OAuth / OAuth configuration
OIDC_ISSUER_URL=
OIDC_CLIENT_ID=
OIDC_ALLOWED_GROUPS=
# Abilita gli endpoint protetti con il provider configurato
# Enable protected endpoints with a configured provider
ENABLE_AUTH=false

DB_HOST=
DB_PORT=
DB_USERNAME=
DB_PASSWORD=

# Aggiorna il GTFS statico e lo stato dei veicoli / Update static GTFS and vehicle status
IS_PRIMARY=true

PORT=":5005"

# Finestra delle previsioni in minuti per /arrivals
# Forecast window in minutes for /arrivals
ARRIVALS_LOAD_INTERVAL=90
# Ritardo massimo prima di escludere la corsa da /arrivals
# Maximum delay before excluding a trip from /arrivals
ARRIVALS_DELAY_BUFFER=90

# Notifiche Telegram facoltative / Optional Telegram notifications
TELEGRAM_ENABLED=false
TELEGRAM_BOT_TOKEN=
# ID numerici delle chat separati da virgole / Comma-separated numeric chat IDs
TELEGRAM_CHAT_IDS=
# Nome facoltativo dell'istanza. Il valore predefinito è il nome di sistema.
# Optional instance name. Defaults to the system hostname.
TELEGRAM_HOST_NAME=
# Directory persistente e scrivibile. Il valore predefinito è .telegram-state accanto a .env.
# Writable, persistent directory. Defaults to .telegram-state next to .env.
TELEGRAM_STATE_DIR=
```

Con `ENABLE_AUTH=true`, il redirect URI del client OIDC deve essere
`https://<host>/panel/announcements/auth/callback` (o `http` per ambienti
senza TLS). `OIDC_ALLOWED_GROUPS` accetta gruppi separati da virgole. Con
`ENABLE_AUTH=false` il pannello non viene registrato; gli altri endpoint API
restano disponibili.

La pagina iniziale e quella di login, insieme agli eventuali asset, sono in
`internal/panels/announcements/static`. Per collegare handler Go al pannello,
registrarli con `Panel.RegisterAPI` prima di montare `Panel.Mux()`; i relativi
endpoint sono protetti dalla sessione OIDC.

With `ENABLE_AUTH=true`, the OIDC client's redirect URI must be
`https://<host>/panel/announcements/auth/callback` (or `http` in environments
without TLS). `OIDC_ALLOWED_GROUPS` accepts comma-separated group names. With
`ENABLE_AUTH=false`, the other API endpoints remain available and panel
registration is disabled.

The landing and login pages and their assets are in
`internal/panels/announcements/static`. To connect Go handlers to the panel,
register them with `Panel.RegisterAPI` before mounting `Panel.Mux()`. The
OIDC session protects these endpoints.

> [!WARNING]
> Le variabili `OIDC_*` sono richieste quando `ENABLE_AUTH=true`. Il token e gli ID delle chat Telegram sono richiesti quando `TELEGRAM_ENABLED=true`. Le variabili di configurazione GTFS, database, porta, ruolo e intervalli sono obbligatorie.
>
> The `OIDC_*` variables are required when `ENABLE_AUTH=true`. The Telegram bot token and chat IDs are required when `TELEGRAM_ENABLED=true`. GTFS, database, port, role and interval settings are required.

### Notifiche Telegram - Telegram notifications

Le notifiche sono facoltative. Con `TELEGRAM_ENABLED=true`, ogni istanza segnala gli errori operativi dei job GTFS statici e realtime, del database, del feed RSS e dell'API. Per gli import GTFS, l'avviso indica la fase fallita e, per gli errori del feed, i bacini coinvolti. Per il realtime riporta anche i byte ricevuti e il codice FTP, quando disponibile. Gli errori ravvicinati vengono raggruppati, con un avviso per operazione ogni 30 minuti per host. Il riepilogo arriva via Telegram e il dettaglio tecnico è nei log.

Per un panic HTTP, l'avviso mostra il metodo, il percorso e i parametri della richiesta. I valori dei parametri di autenticazione riconosciuti vengono oscurati. L'avviso include anche il messaggio del runtime Go o il tipo del panic e la prima riga di codice applicativo nello stack, quando disponibile. Lo stack completo è nei log del servizio.

Il messaggio di prova viene inviato alla prima associazione tra bot, host e chat. Ai riavvii l'istanza usa lo stato salvato in `.telegram-state`, accanto a `.env`. Per i deploy che sostituiscono la directory di lavoro, imposta `TELEGRAM_STATE_DIR` su una directory persistente e scrivibile dall'utente del servizio. Una nuova chat riceve il test al primo avvio con la configurazione aggiornata.

Per gli errori fatali, il processo tenta la consegna prima di terminare, con un limite di 5 secondi. Gli errori nella lettura di `.env` possono essere notificati se la configurazione Telegram valida è già presente nell'ambiente del processo.

Notifications are optional. With `TELEGRAM_ENABLED=true`, each instance reports operational errors from static and realtime GTFS jobs, the database, the RSS feed and the API. GTFS import alerts identify the stage that failed and, for feed errors, the affected basins. Realtime alerts also include the bytes received and the FTP status code when available. Errors that occur close together are grouped, with at most one alert per operation every 30 minutes on each host. Telegram carries the summary and the logs contain the technical details.

For an HTTP handler panic, the alert shows the request method, path and query parameters. Recognized authentication parameter values are redacted. The alert also includes the Go runtime message or panic type and the first line of application code in the stack when available. The service logs contain the full stack trace.

The test message is sent the first time a bot, host and chat are associated. Across restarts, the instance uses state stored in `.telegram-state` next to `.env`. For deployments that replace the working directory, set `TELEGRAM_STATE_DIR` to a persistent directory writable by the service user. A new chat receives the test at the first startup with the updated configuration.

For fatal errors, the process attempts delivery before exiting, with a five-second limit. Errors reading `.env` can be reported when valid Telegram configuration is already available in the process environment.

```env
TELEGRAM_ENABLED=true
TELEGRAM_BOT_TOKEN=
TELEGRAM_CHAT_IDS=123456789,987654321
TELEGRAM_HOST_NAME=server-daniele
```

Usa lo stesso token su entrambi gli host e assegna a ciascuno un `TELEGRAM_HOST_NAME` diverso. Se omesso, viene usato il nome di sistema. Ogni host invia ai destinatari elencati nella sua configurazione. Puoi usare entrambi gli ID privati o l'ID di un gruppo che contiene il bot. Tratta il token come una password.

Per trovare gli ID privati, ogni destinatario deve aprire il bot e inviargli `/start`. Leggi poi `message.chat.id` per ciascun messaggio con il metodo [getUpdates della Bot API](https://core.telegram.org/bots/api#getupdates). Per un gruppo, aggiungi il bot e invia un comando rivolto al bot nel gruppo.

Use the same token on both hosts and assign each a different `TELEGRAM_HOST_NAME`. The system hostname is used by default. Each host sends notifications to the recipients in its configuration. You can use both private chat IDs or the ID of a group the bot has joined. Treat the token like a password.

To find private chat IDs, each recipient must open the bot and send `/start`. Read `message.chat.id` for each message using the [Bot API getUpdates method](https://core.telegram.org/bots/api#getupdates). For a group, add the bot and send a command addressed to it in the group chat.

## Crediti - Credits

Ringraziamo di cuore il Centro Elaborazione Dati di START Romagna per averci fornito l'accesso ai dati GTFS e realizzato il nostro sogno.

Un grande GRAZIE va a [@Leocraft1](https://github.com/Leocraft1) perché senza di lui questo progetto sarebbe nato male e "storto".

---

Many thanks to START Romagna's IT team.

A big THANK YOU goes to [@Leocraft1](https://github.com/Leocraft1) because without him this project would have got off to a bad start.
