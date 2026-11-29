# SuplaOS

[English](../../README.md)

System na Raspberry Pi 4/5, komputery x86-64 i maszyny wirtualne
([Proxmox, VirtualBox, VMware, Hyper-V](virtual-machines.md)), przygotowany pod
[supla-docker](https://github.com/SUPLA/supla-docker), czyli własny serwer
Supli w domu. Wgrywasz obraz na kartę albo dysk, włączasz urządzenie
i resztę robisz z przeglądarki. Oprócz Supli można dołożyć dodatki:
brokera MQTT, Zigbee2MQTT, Zigbee2Supla, SUPLA Scripts, Node-RED, Supla Device for Linux.

Projekt jest na wczesnym etapie. Obraz dla Raspberry Pi działa na Pi 4
z dyskiem SSD i na Pi 3B+ (Supla działa tam dobrze, ale przy 1 GB RAM nie
dokładałbym wiele więcej), wciąż czeka na test na Pi 5. Obraz x86-64 działa
na terminalu HP T630. Jeśli możesz pomóc, zobacz [testowanie](testing.md).
Obrazy są w [Releases](https://github.com/Goral64/SuplaOS/releases).

## Pierwsze uruchomienie

Opis krok po kroku, od wgrania obrazu do pierwszego urządzenia, jest
w [pierwszych krokach](start.md).

Podłącz urządzenie kablem do routera, adres dostanie przez DHCP. Otwórz
w przeglądarce https://suplaos.local:8443 (http://suplaos.local przekieruje
tam, adres IP widać też na ekranie podłączonym do urządzenia) i zaloguj się
hasłem `supla`. Panel najpierw poprosi o jego zmianę, nowe hasło działa też przy
SSH (`ssh supla@suplaos.local`, które też poprosi o nowe hasło, jeśli
zalogujesz się tam najpierw). Potem wybierasz język, strefę czasową, nazwę
urządzenia (i Wi-Fi, jeśli urządzenie je ma) i od razu możesz zainstalować
Suplę. Wi-Fi można też ustawić później w System, Sieć, potem kabel nie
jest już potrzebny.

Bez kabla też się da, jeśli urządzenie ma Wi-Fi: gdy przez 2 minuty nie
znajdzie sieci, tworzy własną, `SuplaOS-XXXX` z hasłem `suplaos-setup`.
Połącz z nią telefon, panel otworzy się sam (albo otwórz
https://192.168.4.1:8443), i wybierz swoje Wi-Fi. Urządzenie się z nim
połączy, a telefon wraca do Twojej sieci. Tak samo dzieje się później, gdy
urządzenie straci sieć, np. po zmianie hasła Wi-Fi w routerze. Po kreatorze
ta sieć ma hasło tego urządzenia, losowe: jest w System, Sieć (zapisz je)
i na ekranie podłączonym do urządzenia. Tam też można tę sieć wyłączyć.

Sieć bez DHCP: urządzenie bierze wtedy adres 169.254.x.x (i dalej pyta
o DHCP). Komputer podłączony do niego kablem bezpośrednio dostaje taki
adres też i otwiera panel, https://suplaos.local:8443 albo adres z ekranu;
adres ustawia się ręcznie w System, Sieć. Można też zalogować się na
ekranie podłączonym do urządzenia i uruchomić `sudo nmtui`, ekran podpowie
to po minucie bez adresu. Urządzenie z Wi-Fi tworzy wtedy również własną
sieć, jak wyżej.

Klucze SSH dodaje się w System, Dostęp. Gdy jest już klucz, można tam
ustawić, żeby SSH wpuszczało tylko z kluczem, bez hasła.

Nie pamiętasz hasła? Przy Raspberry Pi włóż kartę do komputera i utwórz
na jej partycji startowej (tej, którą widzi Windows) pusty plik
`reset-password`. Na komputerze albo maszynie wirtualnej wybierz w menu
startowym „SuplaOS: reset the password”. Po starcie hasło znowu brzmi
`supla` i panel poprosi o nowe, jak w świeżym systemie. Dodatki, ich dane
i klucze SSH zostają bez zmian.

Przeglądarka na początku ostrzeże przed certyfikatem, bo urządzenie tworzy
własny. Zaakceptuj go albo lepiej raz zainstaluj certyfikat CA urządzenia
(System, Dostęp w panelu, [jak](certificate.md)). Zwykłe HTTP nie jest
używane, także w sieci lokalnej.

Z własną domeną (albo darmową z DuckDNS lub deSEC) urządzenie może zamiast
tego dostać certyfikat Let's Encrypt, zaufany bez instalowania czegokolwiek,
zobacz [własna domena](domain.md).

## Dodatki

Dodatki instaluje się, konfiguruje i aktualizuje w panelu, w zakładce Dodatki.
Po instalacji Supli Supla Cloud jest pod `https://<adres urządzenia>`.
Pierwsze konto można podać już przy instalacji Supli (także w kreatorze
pierwszego uruchomienia) albo założyć później na stronie dodatku Supla.
Interfejs Zigbee2MQTT jest pod `https://<adres urządzenia>:8080`, udostępnia
go panel po zalogowaniu. Z [własną domeną](domain.md) panel i dodatki mają
też własne nazwy na porcie 443.

Konto z publicznego Supla Cloud można tu przenieść razem z urządzeniami,
scenami i historią pomiarów, a urządzenia i kanały zachowują swoje ID:
zobacz [przeniesienie z Supla Cloud](migration.md).

[SUPLA Scripts](https://github.com/fracz/supla-scripts) jest pod
`https://<adres urządzenia>:8444`. Loguje się tam tokenem osobistym z Supla
Cloud (Konto, Bezpieczeństwo, Osobiste tokeny dostępowe) z dostępem do
konta, urządzeń i kanałów, a potem zakłada login i hasło do samego SUPLA
Scripts. Działa z Cloud na tym urządzeniu i z cloud.supla.org. Obraz buduje
SuplaOS z wydań supla-scripts.

Gdy Supla działa na tym samym urządzeniu, na stronie dodatku SUPLA Scripts
jest Połącz z Supla Cloud: panel zakłada w Cloud aplikację OAuth (na podanym
koncie, hasło nie jest zapisywane) i od tej pory SUPLA Scripts pozwala
logować się przez Supla Cloud i od razu dostaje zmiany kanałów. Bez Supli na
urządzeniu ustawienia dodatku przyjmują aplikację OAuth założoną ręcznie
(Integracje, Moje aplikacje OAuth, adres przekierowania https://<adres
urządzenia>:8444/authorize).

[Node-RED](https://nodered.org) jest pod `https://<adres urządzenia>:1880`,
też przez panel, po zalogowaniu do niego. Ma od razu
[węzły Supli](https://github.com/Goral64/SuplaNodeRED) i gotowe połączenie
z Suplą, które bierze ustawienia z dodatku. Gdy Supla działa na tym samym
urządzeniu, Połącz z Supla Cloud na stronie dodatku Node-RED robi dla niego
token osobisty (hasło nie jest zapisywane). Dla innego Cloud, np.
cloud.supla.org, wklej w ustawieniach dodatku token zrobiony tam. Z dodatkiem
Mosquitto węzły Supli czytają stan kanałów przez MQTT (gdy w dodatku Supla
MQTT jest włączone), a węzły MQTT łączą się z serwerem `mosquitto`, port 1883,
z loginem `${MQTT_USERNAME}` i hasłem `${MQTT_PASSWORD}`.

Supla Device for Linux uruchamia
[supla-device-linux](https://github.com/SUPLA/supla-device/tree/main/extras/examples/linux)
i pozwala zrobić własne urządzenia Supli. Każde urządzenie to jeden plik
YAML, edytowany na stronie dodatku w formularzu (ze sprawdzeniem, co kanał
odczyta) albo jako YAML (albo w `/srv/suplaos/stack/var/sd4l/devices`), a
jego kanały biorą wartości z poleceń, plików, MQTT albo HTTP. Przy pierwszym
uruchomieniu jest przykład z temperaturą procesora i obciążeniem. W plikach
`${SUPLA_SERVER}`, `${SUPLA_EMAIL}` i `${SUPLA_SECURITY_LEVEL}` pochodzą z
ustawień dodatku (gdy Supla działa na urządzeniu, łączy się z lokalnym
serwerem), a `${MQTT_HOST}`, `${MQTT_PORT}`, `${MQTT_USERNAME}` i
`${MQTT_PASSWORD}` z dodatku Mosquitto albo z ustawień. Zapis na stronie
dodatku sam go restartuje, po zmianie przez SSH trzeba to zrobić samemu.
Polecenia działają w kontenerze, nie w systemie: jest tam bash, curl, jq,
ping i mosquitto_pub/sub, a własne skrypty wrzuca się do `var/sd4l/scripts`
(`/data/scripts` w kontenerze). Kanały można tylko dopisywać na końcu listy;
po zmianie ich kolejności albo typu Supla odrzuci urządzenie, przed czym
panel ostrzega. GUID każdego urządzenia jest w `var/sd4l/state`, który
trafia do [pełnej kopii](backup.md).

To samo można zrobić przez SSH poleceniem `suplaos`:

    suplaos list
    suplaos info supla
    suplaos install supla
    suplaos run supla console supla:user:create

ZigBee z koordynatorem USB:

    suplaos install mosquitto
    suplaos install zigbee2mqtt ZIGBEE_ADAPTER=/dev/serial/by-id/usb-... ZIGBEE2MQTT_USB_ADAPTER=zstack
    suplaos install zigbee2supla Z2S_SUPLA_EMAIL=ty@example.com

Ustawienia zmienia się później przez `suplaos config <dodatek> KLUCZ=WARTOŚĆ`.
Wszystko jest w `/srv/suplaos`: wygenerowany projekt compose w `stack/`,
kopie bazy w `backups/`.

Instrukcje do Supla Cloud często podają polecenia w stylu
`docker compose exec -u www-data supla-cloud php bin/console ...`, np. do
zmiany limitów konta (na to jest też karta na stronie dodatku Supla
w panelu). W SuplaOS to samo robi się przez `suplaos run supla console`:

    suplaos run supla console supla:user:change-limits ty@example.com

`suplaos run supla console list` pokazuje wszystkie polecenia konsoli. SQL
wysyła się do kontenera bazy przez `suplaos run supla sql`, jako skrypt albo
pojedyncze zapytanie, a bez argumentów otwiera się klient MariaDB:

    suplaos run supla sql < skrypt.sql
    suplaos run supla sql -e "select email from supla_user"

Inne polecenia `docker compose` działają jako `suplaos compose ...` (np.
`suplaos compose ps`), w projekcie compose SuplaOS.

## Kopie zapasowe

Pełna kopia na stronie Kopie zawiera wszystkie dodatki z danymi i CA
urządzenia, zaszyfrowane hasłem. Może się robić sama codziennie albo co
tydzień, także na udział sieciowy (SMB albo NFS). Żeby przenieść się na inne
urządzenie albo nową kartę SD, przywróć ją tam w kreatorze pierwszego
uruchomienia. Zobacz [pełna kopia](backup.md).

Same kopie bazy Supli są na stronie dodatku Supla, a panel robi je też przed
każdą aktualizacją Supli. Przywróć wczytuje kopię z powrotem: najpierw
powstaje kopia bieżących danych, a jeśli wczytanie się nie uda, wracają one
na miejsce.

Przez SSH:

    suplaos backup supla
    suplaos restore supla supla-20261024141039.sql.gz

## Aktualizacje

Panel pokazuje dostępne aktualizacje w zakładce Aktualizacje i instaluje je
jednym przyciskiem: pakiety Debiana, jądro Raspberry Pi i sam SuplaOS, który
ma własne repozytorium apt. Przez SSH to `sudo suplaos upgrade`. Poprawki
bezpieczeństwa i aktualizacje stabilnego Debiana instalują się też same
codziennie (można to wyłączyć na tej samej stronie), a panel przypomina
o restarcie, gdy czeka nowe jądro.

Gdy aktualizacja przynosi nowe wersje plików dodatków, panel sam je
stosuje po aktualizacji, najpierw robiąc kopię, a kontenery tych dodatków
powstają od nowa. Do wersji 1.0 dzieje się to bez pytania.

Supla aktualizuje się w całości i osobno od SuplaOS, gdy supla-docker ma
nowe wydanie: SuplaOS bierze wersje z jego opisu i robi to, co
`supla.sh upgrade` (kopia, pobranie wszystkich obrazów Supli, odtworzenie
kontenerów). Gdy Supla potem nie działa, wszystko wraca, razem z kopią
bazy sprzed aktualizacji. Przycisk jest na stronie Aktualizacje i na
stronie Supli, a przez SSH:

    suplaos supla check
    suplaos supla upgrade

Baza jest jej częścią: gdy `.env.default` wydania ma wyższą wersję,
aktualizacja ją podnosi, po skopiowaniu jej katalogu przy zatrzymanej
Supli. Aktualizacja SuplaOS nie zmienia wersji Supli. Nowa instalacja
zaczyna od najnowszego wydania z MariaDB 12.2.2 (na nowej bazie 12.3.3
migracje Supla Cloud nie przechodzą) i zaraz potem podnosi ją do wersji
z wydania, tak jak aktualizacja.

Przed aktualizacją karta pokazuje, co się zmienia w `.env.default`.
Ustawienia supla-docker, których nie ma w opcjach strony Supli (np. ręczny
krok z opisu wydania), wpisuje się w karcie Własne zmienne i compose:
zmienne nadpisujące `.env.default` i plik compose dokładany po plikach
supla-docker. Zostają przy aktualizacjach i są w pełnej kopii. Obrazy Supli
i bazy zostają takie, jak w zainstalowanym wydaniu, zmienia je tylko
aktualizacja.

Nowsze obrazy pozostałych dodatków pobiera przycisk Aktualizuj na stronie
dodatku. Panel sprawdza co kilka godzin.

Co się zmieniło w kolejnych wersjach, jest w [CHANGELOG.md](CHANGELOG.md).

Pakiet `suplaos` z tego repozytorium jest częścią obrazów. Nie służy do
instalowania na istniejącym Debianie: panel oczekuje konta `supla` i portów
80 i 8443, a pakiet ciągnie Dockera z Debiana.

## Budowanie obrazu

Potrzebny jest Docker.

    tools/build.sh amd64
    tools/build.sh rpi

Obraz trafia do `out/`. Na komputerze x86-64 obraz dla Raspberry Pi buduje się
z emulacją qemu, co trochę trwa. Do szybkiego testu w QEMU:

    tools/run-qemu.sh

SSH jest wtedy na `localhost:2222`.

Na Windowsie z WSL obraz można uruchomić w Hyper-V:

    tools/hyperv.sh

Skrypt konwertuje obraz do VHDX w `F:\Hyper-V\SuplaOS` (inny katalog:
`SUPLAOS_HYPERV_DIR`), tworzy maszynę `SuplaOS-dev` (inna nazwa:
`SUPLAOS_HYPERV_VM`) na pierwszym przełączniku zewnętrznym i ją uruchamia.
Windows poprosi o uprawnienia administratora. Maszyna dostaje adres
z routera, więc `https://suplaos.local:8443` działa jak z prawdziwym
urządzeniem. Każde uruchomienie zastępuje dysk maszyny świeżym
obrazem.

## Licencja

GPL-3.0, zobacz [LICENSE](../../LICENSE).
