# Token Ring Protocol Emulator

Эмулятор протокола Token Ring, написанный на Go 1.25 с использованием только стандартной библиотеки.

## Описание

Программа создает кольцевую сеть из узлов, где каждый узел представлен отдельной горутиной. Узлы передают сообщения по кольцу, пока сообщение не достигнет получателя или не истечет время жизни (TTL).

## Требования

- Go 1.25 или выше

## Сборка

```bash
go build -o tokenring tokenring.go
```

## Запуск

Программа принимает один обязательный аргумент командной строки:

```bash
./tokenring -n <количество_узлов>
```

Где `<количество_узлов>` - это число узлов в кольце (минимум 2).

Пример:
```bash
./tokenring -n 5
```

## Пример работы

```
$ ./tokenring -n 5

Node 5 started. Hash: 1861ebe9...
Node 3 started. Hash: 6af11c83...
Node 2 started. Hash: d0634577...
Node 1 started. Hash: 47f05d36...
Node 4 started. Hash: bcf6e0eb...
--- Start ---
Node 1: RECEIVED msg from 0: Init packet
Node 1: Sending new msg to bcf6e0eb...
Node 2: Passing msg from 1 (TTL: 9)
Node 3: Passing msg from 1 (TTL: 8)
Node 4: RECEIVED msg from 1: Hello from 1
Node 4: Sending new msg to 47f05d36...
Node 5: Passing msg from 4 (TTL: 9)
Node 1: RECEIVED msg from 4: Hello from 4
Node 1: Sending new msg to bcf6e0eb...
Node 2: Passing msg from 1 (TTL: 9)
Node 3: Passing msg from 1 (TTL: 8)
Node 4: RECEIVED msg from 1: Hello from 1
Node 4: Sending new msg to 1861ebe9...
Node 5: RECEIVED msg from 4: Hello from 4
Node 5: Sending new msg to bcf6e0eb...
Node 1: Passing msg from 5 (TTL: 9)
Node 2: Passing msg from 5 (TTL: 8)
Node 3: Passing msg from 5 (TTL: 7)
```

## Формат сообщений

Каждое сообщение представлено структурой `Token`:

- `Data` - текст сообщения
- `Hash` - SHA-384 хэш идентификатора получателя
- `TTL` - время жизни сообщения (уменьшается на 1 при каждой пересылке)
- `SenderID` - идентификатор отправителя

## Особенности

- Каждый узел имеет уникальный хэш, вычисляемый на основе его порядкового номера
- Сообщения передаются по кольцу от узла к узлу
- Узел обрабатывает сообщение, если хэш получателя совпадает с его собственным хэшом
- После обработки сообщения узел генерирует новое сообщение для случайного получателя
- Программа работает бесконечно, создавая непрерывный поток сообщений

## Архитектура

- Используются каналы Go для связи между узлами
- Каждый узел представлен отдельной горутиной
- Сеть организована в виде кольца, где каждый узел связан с двумя соседними