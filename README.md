#### Финальное задание
```
Наверное, каждый хоть раз загружал файлы в какой-либо сервис. Это могли быть фотографии или клипы, которые вы добавляли на свой аккаунт в социальной сети, или мем, которым вы делились со своим другом. Выполнив это задание, вы будете иметь представление, как это работает «под капотом» в Go.

* Вам предстоит написать конвертер азбуки Морзе. Выполнив этот проект, вы научитесь:
* Создавать HTTP-сервер.
* Парсить форму HTML.
* Создавать и регистрировать хендлеры в маршрутизаторе.
* Подгружать файлы из HTML-формы.
* Автоматически определять содержимое файла (текст или код Морзе).
* Использовать методы из пакета, который мы для вас написали, чтобы конвертировать текст в код Морзе или наоборот.
```


* Commands
```
# run tests locally
go test -v -run=TestSprint6Final

# in docker
docker run --rm -v $(pwd):/app -w /app golang:1.24 sh -c "wget -q https://github.com/Yandex-Practicum/go-autotests/releases/download/v0.13.2/firstfloortest -O /usr/local/bin/firstfloortest && chmod +x /usr/local/bin/firstfloortest && go build -o cmd/server cmd/main.go && firstfloortest -test.v -test.run=^TestSprint6Final$ -server-binary-path=cmd/server"

# build server ( in project root dir)
go build -o server cmd/main.go
./server


```