# Anonimowe raporty

[In English](../reports.md)

SuplaOS może wysyłać mi krótki, anonimowy raport. Domyślnie jest to wyłączone:
włącza się w kreatorze pierwszego uruchomienia (krok 2) albo później w System,
Ogólne, Anonimowe raporty. Jest tam też przycisk, który pokazuje dokładnie to,
co zostanie wysłane, i drugi, który losuje nowy numer instalacji.

Raporty pozwalają mi zobaczyć, na jakim sprzęcie SuplaOS działa, czy instalacja
przechodzi i które dodatki sprawiają kłopot, bez wypytywania każdego na forum.

## Kiedy

- zaraz po włączeniu, potem raz dziennie,
- po zakończeniu kreatora,
- gdy nie uda się operacja na dodatkach (instalacja, ustawienia, aktualizacja,
  uruchomienie lub zatrzymanie, przywrócenie pełnej kopii). Wtedy raport ma też
  nazwę operacji i ostatnie 30 linii jej logu.

## Co zawiera

- losowy numer instalacji, żeby odróżnić urządzenia, nie ludzi,
- wersję SuplaOS, architekturę procesora, model płytki albo komputera
  (np. `Raspberry Pi 4 Model B Rev 1.4`), wersję jądra i Debiana,
- liczbę procesorów, pamięć, rozmiar dysku i wolne miejsce, godziny od startu,
- zainstalowane dodatki i to, czy ich kontenery działają,
- wydanie supla-docker oraz liczbę urządzeń, kanałów i aplikacji klienckich
  w bazie Supli.

Nigdy nie ma w nim e-maila, haseł, adresów IP, nazwy urządzenia, domeny ani
nazw urządzeń i kanałów. Przed wysłaniem logu panel wycina z niego hasła
dodatków, e-maile, domenę, nazwę urządzenia, adresy IP i długie ciągi znaków
wyglądające na tokeny albo identyfikatory.

## Dokąd trafia

Na mój serwer, `https://suplaos-reports.goral64.pl/reports`. Odbiornik zapisuje
tylko pola wymienione wyżej, nie zapisuje adresów nadawców, nie ma logu dostępu
i kasuje raporty starsze niż rok. Jego kod jest w
[`server/reports`](../../server/reports).
