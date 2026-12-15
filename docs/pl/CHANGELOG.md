# Zmiany

[In English](../../CHANGELOG.md)

## Niewydane

- Anonimowe raporty, domyślnie wyłączone: raz dziennie, po kreatorze i po
  nieudanej operacji na dodatkach. Włącza się je w kreatorze albo w System,
  gdzie panel pokazuje też dokładnie to, co wysyła. Szczegóły:
  [anonimowe raporty](reports.md).
- Kopię SuplaDroid można przywrócić w kreatorze albo na stronie Kopie:
  wczytuje się jej baza Supli, reszta zostaje. Szczegóły:
  [pełna kopia](backup.md).
- Kopia bazy Supli albo SUPLA Scripts zaraz po starcie bazy (np. aktualizacja
  Supli tuż po aktualizacji SuplaOS) padała z „Can't connect to local server”.
  Teraz czeka do dwóch minut, aż baza odpowie.

## 0.19.0

- Supla Device for Linux 26.12. MQTT w plikach urządzeń wymaga teraz
  `use_ssl` w sekcji `mqtt:`, bez tego urządzenie nie startuje. Formularz
  i przykład w instrukcji mają już `use_ssl: false`, ale do pliku pisanego
  ręcznie trzeba tę linię dopisać.
- Supla Device for Linux: MQTT przez TLS (zwykle port 8883) do brokera
  spoza SuplaOS, ustawiane przez Szyfrowanie MQTT w ustawieniach dodatku.
  Pliki urządzeń dostają to przez `${MQTT_USE_SSL}` i `${MQTT_VERIFY_CA}`.
  Formularz wpisuje je w nową sekcję `mqtt:`, a tę, którą wpisał wcześniej
  (z `use_ssl: false`), zamienia przy najbliższej zmianie urządzenia.
- Node-RED 5.0.10 z węzłami Supli 0.1.5. `connectedCode` w stanie z MQTT
  ma teraz nazwy jak w Cloud, np. `NOT_CONNECTED` zamiast `DISCONNECTED`,
  warto sprawdzić przepływy, które go porównują.

## 0.18.3

- Zigbee2MQTT: nowy typ koordynatora deconz-38400 dla ConBee I, RaspBee
  i RaspBee II. Od wersji 2.14.3 Zigbee2MQTT łączy się z deconz z prędkością
  115200, a to działa tylko z ConBee II i III, starsze nie startują. Kto ma
  jeden z nich, przestawia typ na deconz-38400 na stronie Zigbee2MQTT.

## 0.18.2

- Panel startuje od razu po pierwszej instalacji pakietu suplaos, a nie
  dopiero po ponownym uruchomieniu systemu.
- Pakiet suplaos zainstalowany na innym Debianie oddaje /srv/suplaos kontu
  supla albo pierwszemu użytkownikowi z grupy docker lub sudo, żeby
  polecenie suplaos działało tam bez sudo.

## 0.18.1

- Po aktualizacji SuplaOS panel pamięta ostatnie sprawdzenie aktualizacji
  Supli i nowszych obrazów dodatków, zamiast pokazywać je jako jeszcze
  niesprawdzone.

## 0.18.0

- Nowy dodatek Supla Device for Linux: własne urządzenia Supli, każde jako
  plik YAML dla supla-device-linux, z kanałami zasilanymi przez polecenia,
  pliki, MQTT albo HTTP. Gdy na urządzeniu są Supla i Mosquitto, łączy się
  z nimi sam. Urządzenia dodaje się, edytuje i usuwa na stronie dodatku, w
  formularzu albo jako YAML, a strona pokazuje też GUID i ostatni stan
  każdego z nich. Sprawdź przy kanale uruchamia jego źródło w dodatku i
  pokazuje wartości, które odczyta urządzenie. Każdy kanał zachowuje swój
  numer, więc usunięcie jednego nie przesuwa pozostałych. Jak to ustawić:
  [Supla Device for Linux](sd4l.md). Obraz buduje SuplaOS z wydań
  supla-device.

## 0.17.0

- Zapomniane hasło: na Raspberry Pi pusty plik `reset-password` na
  partycji startowej karty, na komputerze albo maszynie wirtualnej wpis
  „SuplaOS: reset the password” w menu startowym przywraca hasło `supla`.
  Panel prosi wtedy o nowe, jak w świeżym systemie. Menu startowe na
  x86-64 pokazuje się przez 3 sekundy zamiast 1. Strona logowania mówi,
  jak to zrobić.

## 0.16.2

- Przerwa w sieci (wyjęty kabel, brak DHCP) nie odtwarza już Supla Cloud,
  supla-server i zigbee2supla, raz przy utracie adresu i drugi raz po jego
  powrocie. Adres urządzenia w ustawieniach kontenerów zostaje taki jak był,
  dopóki sieć nie wróci.

## 0.16.1

- Nowa instalacja Supli zaczyna od MariaDB 12.2.2, bo na nowej bazie
  z supla-docker v26.11 (12.3.3) migracje Supla Cloud nie przechodzą. Teraz
  zaraz po instalacji baza jest podnoszona do wersji z wydania, tak samo
  jak przy aktualizacji, więc strona Aktualizacje nie pokazuje od razu
  czekającej aktualizacji.
- Sieć bez DHCP: urządzenie bierze adres 169.254.x.x i dalej pyta o DHCP.
  Komputer podłączony kablem bezpośrednio otwiera panel, a adres ustawia
  się ręcznie w System, Sieć. Ekran podłączony do urządzenia po minucie
  bez adresu pokazuje podpowiedź (`sudo nmtui`), a urządzenie z Wi-Fi
  tworzy wtedy także własną sieć.

## 0.16.0

- Logowanie do panelu: złe hasła liczą się też ze wszystkich adresów
  razem. Dotąd licznik po adresie dało się ominąć podrobionym nagłówkiem
  proxy. Po 20 złych hasłach logowanie czeka, także z dobrym; zalogowane
  już panele działają dalej.
- Wi-Fi urządzenia bez sieci: po kreatorze ma własne, losowe hasło zamiast
  `suplaos-setup`. Jest w System, Sieć i na ekranie podłączonym do
  urządzenia, tam też można tę sieć wyłączyć.
- Karta kluczy SSH: SSH może wpuszczać tylko z kluczem, bez hasła.

## 0.15.1

- Strona Kopie: na świeżej instalacji nie pokazuje już nieudanej kopii
  automatycznej z roku 1, zanim zrobi się pierwsza.
- Pierwsza kopia automatyczna na urządzeniu nie udawała się, gdy nie było
  tam jeszcze żadnej kopii (brak katalogu na kopie).

## 0.15.0

- Pierwsze kroki: opis krok po kroku od wgrania obrazu do pierwszego
  urządzenia, także przez aplikację SUPLA.
- Strona System, Raport do zgłoszenia: wersje, sprzęt, stan dodatków i ich
  kontenerów oraz ostatnia nieudana operacja z końcem logu, gotowe do
  wklejenia na forum. Bez haseł, tokenów, adresów e-mail i domeny.
- Karta domeny, Port z internetu: gdy router przekierowuje inny port niż
  443 (np. 9443), Użyj domeny ustawia z nim adresy Supla Cloud i SUPLA
  Scripts. Adres ustawiony wcześniej ręcznie z portem go zachowuje.
- Zakończenie przenoszenia z Supla Cloud kasuje jego token w lokalnym
  Cloud, chyba że przeniesione z nim SUPLA Scripts może go jeszcze używać.

## 0.14.0

- Karta przeniesienia z Supla Cloud mówi, jaki e-mail ma być
  w urządzeniach: z innym urządzenie rejestruje się poza swoim wpisem
  z historią.
- Pełna kopia wgrana w panelu nie zostawia już folderu kopii należącego
  do roota, na którym potem padało `suplaos backup` użytkownika.
  Aktualizacja oddaje taki folder.
- Nieudane „Przygotuj przeniesienie” nie zostawia już tokenu osobistego
  w lokalnym Cloud.
- Przeniesienie kopiuje też kolumnę temperatury z historii kanałów
  wilgotności, wcześniej było tam 0.
- Node-RED 5.0.10 z węzłami Supli 0.1.3.
- Przeniesienie z Supla Cloud zakończone za wcześnie można wznowić:
  po ponownym odczytaniu konta karta proponuje to dla urządzeń, które są
  tu ze swoim ID i GUID. Urządzenia już tu połączone zachowują ustawienia,
  chyba że je zaznaczysz, nic innego nie powstaje drugi raz.
- Strona Supli, karta Własne zmienne i compose: własne zmienne `.env`
  i własny plik compose dla supla-docker, zachowywane przy aktualizacjach
  i w pełnej kopii. Karta aktualizacji pokazuje zmiany `.env.default`.
- Komunikaty błędów w polskim panelu są po polsku. Te, które przychodzą
  z Dockera albo z Supla Cloud, zostają bez zmian, tak samo logi zadań.

## 0.13.0

- Supla aktualizuje się z wydaniami supla-docker, już nie z SuplaOS:
  karta na stronach Aktualizacje i Supla pokazuje wydanie z wersjami
  z jego opisu i aktualizuje całą Suplę tak jak `supla.sh upgrade`. Gdy
  potem nie działa, wszystko wraca, z bazą z kopii (pomiary z tych kilku
  minut przepadają). W terminalu: `suplaos supla check`
  i `suplaos supla upgrade`.
- Aktualizacja SuplaOS nie zmienia wersji Supli. Pierwsza, do 0.13.0,
  tworzy jej kontenery od nowa, na tych samych obrazach.
- Baza aktualizuje się razem z Suplą, gdy `.env.default` wydania ma
  wyższą wersję (w v26.11 to 12.3.3). Najpierw jej katalog jest kopiowany
  przy zatrzymanej Supli i wraca, gdy aktualizacja się nie uda. Potrzeba
  na to tyle wolnego miejsca, ile zajmuje baza.
- Nowa instalacja Supli zaczyna od najnowszego wydania, z MariaDB 12.2.2,
  bo od zera na 12.3.3 nie wstaje. Nowsza baza jest wtedy aktualizacją.
- Aktualizacja SUPLA Scripts nie może już wymienić bazy Supli, która
  używa tego samego tagu obrazu.

## 0.12.2

- Supla aktualizuje się w całości, razem z SuplaOS: Supla Cloud
  i supla-server to zestaw sprawdzony razem, a nie każde osobno najnowszy
  obraz. Ta aktualizacja przynosi Suplę 26.11.01, najpierw robi kopię
  bazy. Nowszej Supli nie cofa.
- Panel pokazuje, gdy supla-server nie działa, choć jego kontener jest
  uruchomiony, a instalacja, aktualizacja albo przywracanie Supli kończy
  się wtedy błędem zamiast „Gotowe”.

## 0.12.1

- Przeniesienie z Supla Cloud: „Dociągnij nowszą historię” pomijało
  pomiary źródła sprzed przestawienia urządzenia, jeśli zdążyło już
  zapisać coś tutaj. Jeśli przenoszenie nie jest jeszcze zakończone,
  kliknij je jeszcze raz, brakujące wpisy zostaną dodane.
- Zakończenie przenoszenia ostrzega o nieprzeniesionych urządzeniach
  i o niepełnej historii. Nieudane kopiowanie historii nie wygląda już na
  udane.
- Da się przenieść konto z własnego serwera, gdzie lokalizacja
  i identyfikator dostępu mają często ID 1, na świeżą Suplę. Było to
  odrzucane, bo nowe konto tutaj dostaje te same ID.

## 0.12.0

- Limity kont Supla Cloud (urządzenia, lokalizacje, sceny itd.) można
  podnieść na stronie dodatku Supla jednym kliknięciem, bez konsoli:
  Domyślne (jak w nowym koncie), Duże (dwa razy większe), Bardzo duże (pięć
  razy) i Maksymalne (dziesięć razy, na ile pozwala Cloud). Karta pokazuje
  też, ile z każdego limitu konto już wykorzystuje.

## 0.11.2

- Panel mógł odrzucić komputer z sieci domowej komunikatem „Dostęp
  z internetu jest wyłączony”, gdy łączył się przez IPv6 z adresu
  publicznego, np. pod suplaos.local. Sieci ogłaszane przez router liczą
  się teraz jako lokalne, także gdy urządzenie dostało tylko pojedynczy adres
  (DHCPv6), tak samo połączenia na prywatny adres IPv6 urządzenia. Odrzucony
  adres trafia do logu panelu.

## 0.11.1

- Urządzenia Supli na ESP8266 (np. Zamel z firmware 2.8.x) nie łączyły się
  z supla-server: znają tylko RSA i odrzucały jego certyfikat podpisany
  ECDSA. Certyfikat portu 2016 podpisuje teraz drugie CA urządzenia,
  z kluczem RSA. Urządzenia z Custom CA potrzebują nowego CA z karty na
  stronie dodatku Supla, stare już nie pasuje. CA dla przeglądarek zostaje
  to samo.
- Pliki dodatków (np. to CA) mogły jeszcze przez kilka dni po zmianie
  zostawać stare w przeglądarce.

## 0.11.0

- Nowy dodatek: Node-RED z węzłami Supli. Edytor jest przez panel, po
  zalogowaniu, gotowe połączenie z Suplą bierze token i MQTT z dodatku,
  a Połącz z Supla Cloud na stronie dodatku robi token. Zobacz
  [Dodatki](README.md#dodatki).
- Gdy adres Cloud ma inny port niż Cloud na urządzeniu (przekierowany
  w routerze, np. `:9443`), urządzenie słucha też na nim. Node-RED i SUPLA
  Scripts nie znajdowały wcześniej niczego pod tym adresem.

## 0.10.2

- Rejestracja w cloud.supla.org: sprawdzenie domeny pyta publiczny DNS przez
  HTTPS. Router, który sam odpowiada na zapytania DNS, podawał lokalny adres
  domeny i karta nie pozwalała przejść dalej.

## 0.10.1

- Supla Cloud można zarejestrować w cloud.supla.org z panelu (karta na
  stronie Supla), ze sprawdzeniem warunków rejestracji i jej stanem. Opis
  w [własnej domenie](domain.md#rejestracja-w-cloudsuplaorg).
- Karta certyfikatu CA dla urządzeń podawała jako serwer adres Cloud razem
  z portem, a także domenę, której certyfikat nie ma. Gdy Cloud jest pod
  domeną, podaje teraz adres urządzenia.

## 0.10.0

- Własna domena: panel i dodatki z interfejsem WWW (Zigbee2MQTT, SUPLA
  Scripts) dostają własne nazwy obok domeny, np. suplaos.example.pl,
  i wszystkie odpowiadają na porcie 443, więc z internetu wystarczy
  przekierować jeden port. Nazwy można zmienić na karcie domeny, certyfikat
  ma je wszystkie. Logujesz się raz, w panelu. Port 443 obsługuje teraz
  panel, połączenia do Supla Cloud przekazuje bez zmian. Opis we
  [własnej domenie](domain.md).
- Panel i Zigbee2MQTT odpowiadają tylko w sieci lokalnej, dopóki nie
  włączysz im dostępu z internetu w System, Dostęp. Jeśli korzystasz
  z panelu z internetu przez przekierowany port, po aktualizacji włącz go
  tam z domu.
- Złe hasła do panelu liczą się osobno dla każdego adresu, a po pięciu
  czekanie rośnie z każdym kolejnym, najwyżej do godziny. Złe hasła wysyłane
  z internetu już cię nie odetną.
- Własna domena: router, który odpowiada na zapytania DNS zamiast serwerów
  dostawcy DNS, jest rozpoznawany także wtedy, gdy oznacza odpowiedzi jako
  autorytatywne (nadal oferuje rekurencję, której te serwery nie mają).

## 0.9.8

- Własna domena: pobieranie certyfikatu za routerem, który sam odpowiada na
  zapytania DNS (także wysłane prosto do serwerów dostawcy DNS), kończyło
  się błędem „time limit exceeded”, nawet z dobrym tokenem. Teraz SuplaOS
  czeka na rekord w jednym kroku i sprawdzenie zostawia Let's Encrypt.
  Trwa to ok. 2 minuty (z OVH 5).

## 0.9.7

- Okna zakończenia przenoszenia i zapomnienia konta źródłowego miały
  Anuluj na obu przyciskach. Przycisk potwierdzenia mówi teraz Zakończ
  przenoszenie albo Zapomnij.

## 0.9.6

- Odczyt konta źródłowego do przeniesienia najpierw sprawdza zakresy tokena
  i wymienia sekcje bez Odczytu. Gdy źródłowy Cloud mimo to czegoś odmówi,
  komunikat pokazuje jego powód i zakresy, które widzi w tokenie.

## 0.9.5

- Zigbee2MQTT startuje od razu z ustawieniami dodatku, bez własnej strony
  pierwszego uruchomienia (która do tego przekierowywała na localhost). Klucz
  sieci i identyfikatory losują się przy pierwszym starcie.
- Typ koordynatora USB (zstack, ember, deconz...) ustawia się w dodatku:
  Zigbee2MQTT nie rozpozna go ze swojego kontenera. Wcześniejsze instalacje
  zachowują typ wybrany na stronie pierwszego uruchomienia.

## 0.9.4

- Bez sieci (bez kabla i bez znanego Wi-Fi w zasięgu przez 2 minuty)
  urządzenie z Wi-Fi tworzy własną sieć, `SuplaOS-XXXX` z hasłem
  `suplaos-setup`. Telefon z nią połączony otwiera panel, w którym wybiera
  się Wi-Fi. Pierwsze uruchomienie nie wymaga już kabla.
- Dociąganie nowszej historii pomiarów pomija kanały usunięte w międzyczasie
  w źródle, zamiast zatrzymywać się na pierwszym z nich.
- Przycisk Otwórz zatrzymanego albo niedziałającego dodatku jest wyszarzony.

## 0.9.2

- Przeniesienie z Supla Cloud przenosi też SUPLA Scripts: sceny, grupy scen,
  termostaty i powiadomienia trafiają do SUPLA Scripts zainstalowanego
  tutaj, razem z odwołaniami do kanałów i do siebie nawzajem. SUPLA Scripts
  wymaga tokena z zakresem Kanały: wykonywanie akcji; jeśli token
  przeniesienia ma tylko zakresy odczytu, w karcie można podać drugi.
  Przeniesienie zaczęte w 0.9.0 albo 0.9.1 też może przenieść SUPLA Scripts.

## 0.9.1

- Przeniesienie z Supla Cloud podnosi limity konta tutaj (liczbę urządzeń,
  lokalizacji, identyfikatorów dostępu, scen, harmonogramów i inne), żeby
  zmieściło się źródło z zapasem. W 0.9.0 konto z ponad 100 urządzeniami
  przenosiło się, ale potem nie dało się dodać żadnego urządzenia.
- Strefa czasowa konta jest przenoszona ze źródła.
- Tytuły okien zadań są przetłumaczone.

## 0.9.0

- Przeniesienie z innego Supla Cloud (strona dodatku Supla): konto
  w publicznym Supla Cloud albo na innym własnym serwerze przechodzi tu
  razem z urządzeniami, kanałami, lokalizacjami, identyfikatorami dostępu,
  grupami kanałów, scenami, harmonogramami, reakcjami, linkami
  bezpośrednimi, ikonami i historią pomiarów. Urządzenia i kanały zachowują
  swoje ID, każde urządzenie dostaje swoje ustawienia, gdy przestawi się je
  na ten serwer. Zobacz [przeniesienie z Supla Cloud](migration.md).
- supla-server ma certyfikat podpisany przez CA urządzenia, z jego adresem.
  Urządzenia mogą go sprawdzać przez Custom CA, certyfikat do wklejenia jest
  na stronie dodatku Supla. Zigbee2Supla sprawdza go tak samo.
- Karta Wi-Fi pokazuje nowe połączenie bez odświeżania strony.

## 0.8.2

- Wentylator obudów Raspberry Pi (System, Ogólne): Argon ONE dostaje obroty
  według temperatury, a jego przycisk zasilania uruchamia system ponownie
  (dwa naciśnięcia) albo go wyłącza (przytrzymanie); wentylatorem na pinie
  GPIO (oficjalny wentylator obudowy Pi 4, Fan SHIM) steruje jądro. Active
  Cooler w Pi 5 nie potrzebuje niczego.
- Klucze SSH w panelu (System, Dostęp): dodawanie klucza publicznego
  i usuwanie.
- Kopie mają własną stronę, System jest podzielony na Ogólne, Sieć i Dostęp.

## 0.8.1

- Wi-Fi działa według przepisów kraju ze strefy czasowej, więc działają
  sieci 5 GHz. Wcześniej Raspberry Pi nie widziało sieci 5 GHz, a sterownik
  Wi-Fi zapełniał ekran komunikatami „set chanspec ... fail”.
- Na ekranie urządzenia są tylko krytyczne komunikaty jądra, reszta jest
  w dzienniku.
- Przywracanie pełnej kopii czeka na nową bazę do 10 minut zamiast 2: na
  Raspberry Pi tyle trwa jej pierwsze uruchomienie.

## 0.8.0

- Pełna kopia urządzenia (System, Pełna kopia): wszystkie dodatki
  z ustawieniami i danymi, CA i własna domena w jednym pliku, zaszyfrowane
  hasłem (age). Przywraca się ją na tym samym urządzeniu albo, w kreatorze,
  na innym, żeby się tam przenieść. Zobacz [pełna kopia](backup.md).
- Kopie automatyczne codziennie albo co tydzień, na dysk urządzenia albo
  udział SMB lub NFS, z kilkoma najnowszymi.
- `suplaos export` i `suplaos import` robią to samo przez SSH.
- Obrazy i aktualizacja dokładają cifs-utils i nfs-common; dołączony do nich
  rpcbind jest wyłączony.

## 0.7.0

- Wi-Fi w panelu (System, Wi-Fi, i w kreatorze pierwszego uruchomienia):
  wyszukiwanie sieci, łączenie, rozłączanie, zapamiętane sieci z włączanym
  albo wyłączanym łączeniem automatycznym. Po restarcie urządzenie łączy się
  z siecią samo, więc kabel można odłączyć.
- Obrazy mają wpa_supplicant, bez którego Wi-Fi nie działało, a obraz x86-64
  także firmware kart Intel i Atheros. Aktualizacja dokłada to samo do
  istniejącej instalacji.

## 0.6.0

- Własna domena z certyfikatem Let's Encrypt (System, Własna domena):
  certyfikat pobierany przez API dostawcy DNS (DNS-01), więc urządzenie nie
  musi być widoczne z internetu. 16 dostawców DNS, domena u rejestratora bez
  API działa przez CNAME do DuckDNS albo deSEC. Certyfikat odnawia się sam.
  Zobacz [własna domena](domain.md).
- Z ustawioną domeną Supla Cloud, SUPLA Scripts i szyfrowany port MQTT
  używają jej certyfikatu, a panel odpowiada nim pod domeną, a certyfikatem
  urządzenia pod nazwą .local i adresem IP. Adresy Supla Cloud i SUPLA
  Scripts można jednym przyciskiem ustawić na domenę.

## 0.5.2

- Nowy certyfikat (np. po zmianie adresu urządzenia) uruchamia ponownie
  tylko usługi, które z niego korzystają: Supla Cloud, a nie bazę danych
  i supla-server.
- Kontenery znajdują urządzenie po nazwie (<nazwa>.local), np. SUPLA Scripts
  dociera do Cloud, gdy jego adres to suplaos.local.
- Po zmianie adresu albo nazwy urządzenia kontenery, które z nich korzystają,
  same dostają nowe wartości (np. adres brokera MQTT w Supla Cloud).

## 0.5.1

- SUPLA Scripts pozwala logować się przez Supla Cloud (OAuth) i dostaje od
  niego zmiany kanałów. Gdy Supla działa na tym samym urządzeniu, aplikację
  OAuth zakłada sam panel (Połącz z Supla Cloud na stronie dodatku).
- supla-server ufa CA urządzenia, więc jego webhooki docierają po HTTPS do
  usług na urządzeniu.
- Przeglądarki nie wpisują już zapamiętanych loginów w pola haseł ustawień
  dodatków (np. Mosquitto), przez co zapis formularza mógł zapisać złe
  wartości.

## 0.5.0

- Nowy dodatek: SUPLA Scripts (sceny, termostaty, polecenia głosowe,
  powiadomienia), na porcie 8444, z własną bazą i kopiami.
- Po aktualizacji dodatki, których skrypty startowe się zmieniły, są
  uruchamiane ponownie, więc nowe skrypty działają od razu.
- Dwie kopie zrobione w tej samej sekundzie już się nie gryzą (np.
  przywrócenie zaraz po zrobieniu kopii).

## 0.4.2

- CA każdego urządzenia ma własną nazwę. CA z 0.4.0 i 0.4.1 miały wszystkie
  tę samą i przeglądarki je myliły, np. Firefox nie otwierał panelu drugiego
  urządzenia. Po aktualizacji wymieniają się same: zainstaluj ponownie
  certyfikat CA (strona System) i usuń stary `SuplaOS suplaos`. Klienci MQTT
  na porcie 8883 też potrzebują nowego CA.
- Zmiana ustawienia Supli nie uruchamia już ponownie jej bazy danych.
- Pierwsze konto Supli można podać od razu przy instalacji Supli, także
  w kreatorze pierwszego uruchomienia.

## 0.4.1

- Kopie można przywracać: Przywróć na stronie dodatku Supla albo
  `suplaos restore supla <plik>`. Najpierw powstaje kopia bieżących danych.
- Wgraj kopię wgrywa pobraną kopię na urządzenie, np. nowe.
- Kopie bazy Supli zawierają teraz też jej procedury.
- Zmiany w SuplaOS można przeczytać w panelu (Zmiany na stronie
  Aktualizacje), także dla wersji czekającej na instalację.
- Uruchom ponownie i Wyłącz otwierają stronę, która czeka na urządzenie
  i sama wraca do panelu, gdy ono wstanie.

## 0.4.0

- Tylko HTTPS. Panel jest teraz pod `https://<nazwa>.local:8443`, port 80
  tylko tam przekierowuje. Supla Cloud zostaje na 443 i nie nasłuchuje już
  na 8081. Interfejs Zigbee2MQTT jest dalej na porcie 8080, ale po HTTPS
  i dopiero po zalogowaniu do panelu.
- Urządzenie ma własny urząd certyfikacji. Wystarczy raz zainstalować jego
  certyfikat (strona System, [jak](certificate.md)), a panel, Supla Cloud,
  Zigbee2MQTT i MQTT na porcie 8883 działają bez ostrzeżeń. Certyfikaty
  odnawiają się same po zmianie nazwy albo adresu urządzenia. Certyfikat
  Cloud nie wygasa już po roku.
- Klienci MQTT ze starym `server.crt` z Mosquitto potrzebują zamiast niego
  certyfikatu CA (strona dodatku Mosquitto albo strona System).
- Nowe pliki dodatków z aktualizacji stosują się same zaraz po niej
  (najpierw z kopią), bez klikania Zastosuj.

Po aktualizacji ze starszej wersji odśwież stronę panelu, jest już pod nowym
adresem, a przeglądarka ostrzega przed certyfikatem, dopóki nie zainstalujesz
CA.

## 0.3.1

- Log aktualizacji systemu otwiera się w tym samym oknie co inne operacje,
  ze stanem i przyciskiem Zamknij; Pokaż log otwiera go później ponownie.
- Potwierdzenia wyglądają jak reszta panelu, a nie jak okienka przeglądarki.
- Anuluj na stronie zmiany hasła.
- Nowa kompilacja tej samej wersji obrazu pokazuje datę zbudowania zamiast
  „26.05.01 → 26.05.01”.
- Nowe wersje supla-docker są sprawdzane codziennie i po przejściu testów
  trafiają tu jako pull request.

## 0.3.0

- Panel co kilka godzin sprawdza, czy dodatki mają nowsze obrazy. Na
  stronie dodatku widać zainstalowaną wersję, nową wersję i link do listy
  zmian, a Aktualizuj jest aktywny tylko wtedy, gdy jest co aktualizować.
  Dodatki z aktualizacją są oznaczone na pulpicie, liście dodatków i
  stronie Aktualizacje.
- Uruchom, Zatrzymaj i Uruchom ponownie zależą od stanu dodatku.
- Aktualizacja dodatku nie tworzy już od nowa kontenerów innych dodatków
  (aktualizacja Supli restartowała zigbee2supla).
- Pulpit: czas pracy w dniach, godzinach i minutach, liczba CPU w osobnej
  linii.

## 0.2.5

- `suplaos run supla sql` wykonuje SQL na bazie Supli: skrypt
  (`< plik.sql`), zapytanie (`-e "..."`) albo klient MariaDB.
- README opisuje, jak uruchamiać polecenia konsoli Supla Cloud, np. zmianę
  limitów konta.

## 0.2.4

- Ustawienia pierwszego startu (nowe klucze SSH, powiększenie partycji)
  działają tylko na obrazach SuplaOS, a nie po instalacji pakietu gdzie
  indziej.

## 0.2.3

- Polska dokumentacja w `docs/pl`.

## 0.2.2

- Przypomnienie o restarcie pojawia się po każdej aktualizacji jądra, także
  automatycznej, i również na pulpicie.
- Automatyczne aktualizacje Debiana można wyłączyć na stronie Aktualizacje.

## 0.2.1

- Przy polskim języku systemu panel nie widział aktualizacji.
- Aktualizacja czeka, gdy apt jest zajęty, zamiast kończyć się błędem.

## 0.2.0

- Aktualizacje Debiana, jądra Raspberry Pi i samego SuplaOS z panelu
  (Aktualizacje) albo przez `sudo suplaos upgrade`. SuplaOS ma własne
  repozytorium apt.
- Nowe wersje plików dodatków stosuje się na żądanie, po zrobieniu kopii.
- qemu-guest-agent w obrazie x86-64, opis maszyn wirtualnych.

## 0.1.0

- Pierwsze obrazy na Raspberry Pi 4/5 i x86-64, z panelem WWW i dodatkami
  Supla, Mosquitto, Zigbee2MQTT i zigbee2supla. Bez aktualizacji, lepiej
  zainstalować 0.2.0 lub nowszy.
