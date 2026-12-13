# Supla Device for Linux

[In English](../sd4l.md)

Dodatek uruchamia [supla-device-linux](https://github.com/SUPLA/supla-device/tree/main/extras/examples/linux)
i pozwala zrobić własne urządzenia Supli z czegokolwiek, co da się odczytać
poleceniem, z pliku, z MQTT albo przez HTTP: temperatura procesora, ping do
routera, zajętość dysku, pogoda z internetu, wartość wysłana przez inny
program na MQTT. Każde urządzenie pojawia się w Supli osobno, ze swoimi
kanałami.

## Instalacja

Dodatki, Supla Device for Linux, Zainstaluj. Wystarczy e-mail konta Supli.
Gdy Supla działa na tym samym urządzeniu, dodatek łączy się z nią sam
(wewnątrz SuplaOS, bez sprawdzania certyfikatu, ruch nie wychodzi poza
urządzenie). Bez niej podaje się jeszcze serwer konta, np. `svr12.supla.org`.
Z dodatkiem Mosquitto broker MQTT też ustawia się sam.

Jak każde nowe urządzenie Supli, nowe urządzenie z tego dodatku rejestruje
się tylko wtedy, gdy w Supla Cloud jest włączona rejestracja urządzeń.

Po pierwszym uruchomieniu jest urządzenie przykładowe z temperaturą
procesora i obciążeniem. Można je przerobić albo usunąć.

## Urządzenia

Na stronie dodatku karta Urządzenia pokazuje wszystkie urządzenia: nazwę,
plik, liczbę kanałów, GUID i kilka ostatnich wpisów stanu, np.
„Registered and ready”. Urządzenie dodaje się, podając nazwę pliku (małe
litery, cyfry, `-` i `_`), np. `garaz`. Startuje z jednym kanałem do
przerobienia.

Edytor ma dwie zakładki. Formularz wystarcza do większości kanałów, a YAML
pokazuje cały plik, tak jak czyta go supla-device-linux. Obie zmieniają
ten sam plik i komentarze w nim zostają. Zapisz i zrestartuj sprawdza plik
i restartuje dodatek, a razem z nim wszystkie jego urządzenia.

Pliki leżą w `/srv/suplaos/stack/var/sd4l/devices`. Można je zmieniać też
przez SSH, ale wtedy dodatek trzeba zrestartować samemu.

## Kanał

Kanał ma typ (termometr, wilgotność, pomiar ogólny, licznik impulsów,
czujnik binarny, przekaźnik...), źródło i odczyt.

Źródło to miejsce, z którego bierze się tekst:

- Polecenie: wynik polecenia powłoki.
- Plik: zawartość pliku.
- MQTT: ostatnia wiadomość z tematu.
- HTTP: odpowiedź na zapytanie GET pod podany adres.

Odczyt mówi, jak z tego tekstu wyjąć liczbę:

- Liczba w wierszu: klucz to numer wiersza, od 0. Brana jest liczba z
  początku wiersza, więc `0.31 0.20 0.10` daje 0.31.
- JSON: klucz to nazwa pola, np. `temp`, albo wskaźnik JSON do pola w
  środku, np. `/current/temperature_2m`.

Mnożnik przelicza wartość, np. 0.001 zamienia tysięczne części stopnia na
stopnie. Termometr z wilgotnością ma dwa klucze i dwa mnożniki.

Przycisk Sprawdź przy kanale uruchamia źródło tak jak urządzenie i pokazuje,
jaką wartość odczyta, a pod nią surowy wynik źródła. Warto go użyć przed
zapisem. Dodatek musi wtedy działać.

## Polecenia

Polecenia działają w kontenerze dodatku, nie w systemie. Jest tam bash,
curl, jq, ping i mosquitto_pub/mosquitto_sub. Własne skrypty wrzuca się do
`/srv/suplaos/stack/var/sd4l/scripts`, a w poleceniu podaje jako
`/data/scripts/nazwa.sh`. Wartości systemowe z `/proc` i `/sys`, np.
obciążenie i temperatura procesora, są widoczne także z kontenera.

## Zmienne

W plikach urządzeń można użyć zmiennych, które dodatek uzupełnia przy
starcie: `${SUPLA_SERVER}`, `${SUPLA_EMAIL}`, `${SUPLA_SECURITY_LEVEL}`,
`${MQTT_HOST}`, `${MQTT_PORT}`, `${MQTT_USERNAME}`, `${MQTT_PASSWORD}`,
`${MQTT_USE_SSL}`, `${MQTT_VERIFY_CA}` i `${SUPLAOS_HOSTNAME}`. Kanał
z MQTT dodany formularzem sam dopisuje sekcję `mqtt:` z tymi zmiennymi. Inne znaki `$`, np. w poleceniach, zostają
bez zmian.

## Numery kanałów

Supla rozpoznaje kanały urządzenia po numerach. Formularz przy pierwszej
zmianie wpisuje każdemu kanałowi `channel_number` i potem go nie zmienia.
Nowy kanał dostaje kolejny wolny numer.

Usunięcie kanału z zarejestrowanego urządzenia albo zmiana jego typu to dla
Supli konflikt i panel o tym ostrzega. Po zapisie urządzenie przestaje się
łączyć, a w Supla Cloud kanał dostaje czerwony znacznik konfliktu. Taki
kanał trzeba usunąć w Cloud. Wtedy urządzenie łączy się znowu, a pozostałe
kanały zachowują numery i historię. Historia usuniętego kanału przepada.
Pod zwolniony numer można potem wstawić kanał innego typu.

Dodawanie nowych kanałów nie powoduje konfliktu.

## Przykłady

Temperatura procesora z pliku, w tysięcznych częściach stopnia:

```yaml
  - type: ThermometerParsed
    channel_number: 0
    temperature: 0
    multiplier: 0.001
    source:
      type: File
      file: /sys/class/thermal/thermal_zone0/temp
      expiration_time_sec: 0
    parser:
      type: Simple
```

Czy router odpowiada na ping, jako czujnik binarny (1 albo 0), co minutę:

```yaml
  - type: BinaryParsed
    channel_number: 1
    state: 0
    source:
      type: Cmd
      command: "ping -c 1 -W 2 192.168.1.1 > /dev/null && echo 1 || echo 0"
    parser:
      type: Simple
      refresh_time_ms: 60000
```

Zajętość dysku w procentach, jako pomiar ogólny:

```yaml
  - type: GeneralPurposeMeasurementParsed
    channel_number: 2
    value: 0
    default_unit_after_value: "%"
    source:
      type: Cmd
      command: "df --output=pcent /data | tail -n 1 | tr -dc 0-9"
    parser:
      type: Simple
```

Pogoda z [Open-Meteo](https://open-meteo.com) (bez klucza, współrzędne
trzeba wpisać swoje), odświeżana co 10 minut:

```yaml
  - type: ThermHygroMeterParsed
    channel_number: 3
    temperature: /current/temperature_2m
    humidity: /current/relative_humidity_2m
    source:
      type: HTTP
      url: "https://api.open-meteo.com/v1/forecast?latitude=52.23&longitude=21.01&current=temperature_2m,relative_humidity_2m"
      refresh_time_ms: 600000
      expiration_time_sec: 3600
    parser:
      type: Json
```

Wartość z MQTT, np. wiadomość `{"t": 22.7}` w temacie `dom/salon`:

```yaml
  - type: GeneralPurposeMeasurementParsed
    channel_number: 4
    value: t
    source:
      type: MQTT
      state_topic: dom/salon
    parser:
      type: Json
```

W YAML potrzebna jest do tego sekcja brokera (formularz dopisuje ją sam):

```yaml
mqtt:
  host: ${MQTT_HOST}
  port: ${MQTT_PORT}
  username: ${MQTT_USERNAME}
  password: ${MQTT_PASSWORD}
  use_ssl: ${MQTT_USE_SSL}
  verify_ca: ${MQTT_VERIFY_CA}
```

`use_ssl` i `verify_ca` wynikają z ustawienia Szyfrowanie MQTT w dodatku
(jest tylko dla brokera spoza SuplaOS, Mosquitto z SuplaOS łączy się bez
szyfrowania). Przy TLS port to zwykle 8883. TLS bez sprawdzania
certyfikatu jest dla brokera z certyfikatem z podpisem własnym.

Sprawdź przy kanale MQTT czeka na jedną wiadomość: zachowaną (retained)
albo pierwszą, która przyjdzie w ciągu 10 sekund. Przy TLS bez
sprawdzania certyfikatu Sprawdź nie działa, kanał w urządzeniu tak.

## Stan urządzenia

Ostatnie wpisy stanu w karcie mówią, co się dzieje:

- „Registered and ready”: urządzenie działa.
- „Registration disabled!”: w Supla Cloud wyłączona jest rejestracja
  urządzeń. Włącz ją, urządzenie samo spróbuje znowu.
- „Channel conflict!”: kanał został usunięty albo zmienił typ, patrz
  Numery kanałów.
- „Not connected to Supla server”: brak połączenia z serwerem.

Więcej szczegółów jest w logach dodatku, każdy wiersz z nazwą urządzenia w
nawiasie, np. `[garaz]`. Nie przejmuj się wpisami `TEST failed: ...`,
supla-device-linux pisze je zawsze.

## Kopie i usuwanie

GUID każdego urządzenia jest w `/srv/suplaos/stack/var/sd4l/state` i trafia
do [pełnej kopii](backup.md). Usuń w karcie kasuje plik urządzenia i jego
GUID. Urządzenie w Supla Cloud zostaje i trzeba je usunąć tam ręcznie. Plik
dodany później pod tą samą nazwą będzie dla Supli nowym urządzeniem.

Wszystkie typy kanałów i ustawienia opisuje
[dokumentacja supla-device-linux](https://github.com/SUPLA/supla-device/blob/main/extras/examples/linux/README.md).
Typy, których formularz nie zna (np. licznik energii, falowniki), edytuje
się w YAML.
