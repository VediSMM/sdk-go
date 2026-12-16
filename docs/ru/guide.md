# Руководство VediSMM Go SDK

## Жизненный цикл клиента и авторизация

Создайте один `Client`/`SDK` и переиспользуйте его. SDK клонирует переданный `http.Client`, сохраняет transport, jar и timeout, но заменяет `CheckRedirect` на `http.ErrUseLastResponse`. Bearer credential не может уйти на другой origin.

Base URL по умолчанию — `https://vedismm.ru/api/v1`. Пользовательский адрес обязан использовать HTTPS; HTTP разрешён только для loopback. Для ротации credential используйте `WithTokenProvider`. Provider получает context и не должен логировать или сохранять token.

Авторизованные запросы передают один credential через `Authorization: Bearer`
и proxy-fallback VediSMM `X-API-Token`; API отдаёт приоритет стандартному
заголовку. Оба заголовка управляются SDK и не должны логироваться.

## Вызов операций

Именованный метод сервиса принимает `context.Context` и `CallOptions`:

- `Path` безопасно подставляет `{parameters}` и отклоняет лишние/пропущенные значения;
- `Query` использует `url.Values` с повторяющимися ключами;
- `Body` кодируется в JSON и может повторяться;
- `RawBody` — одноразовый `io.Reader`, который автоматически не повторяется;
- `BodyFactory` создаёт новый `io.ReadCloser` для каждой безопасной попытки;
- `ContentType`, `Headers`, `IdempotencyKey` и `IfMatch` управляют protocol metadata;
- `Sink` потоково принимает ответ и принадлежит приложению.

Типизированные tracking-методы принимают functional `CallOption`. `WithIdempotencyKey` и `WithIfMatch` сочетаются с `WithCallOptions`: существующие headers, query, timeout, streams и другие transport-настройки копируются, после чего сервис добавляет только канонические path, filter или body.

## Ошибки, cancellation и повторы

Используйте `errors.As` с `*APIError`, `*RateLimitError`, `*PreconditionFailedError`, `*TimeoutError`, `*CancelledError`, `*TransportError`, `*RedirectError` и `*DecodeError`. После маскирования сохраняются status, code, detail, validation errors, request ID и ограниченный `RetryAfter`.

Один context deadline охватывает все попытки. По умолчанию разрешены две дополнительные попытки. `429`, `502`, `503`, `504` и временные transport failures повторяются только для `GET`, `PUT`, `DELETE` либо при `IdempotencyKey`. `Retry-After` ограничен 30 секундами.

## Пагинация

`Pager[T]` — pull iterator. Вызывайте `Next(ctx)`, пока `ok` не станет false. Fetcher получает только непрозрачный cursor предыдущей страницы. Пустые и циклические cursors отклоняются, goroutine не создаётся.

`TrackingLinks.Iterate` и три метода `TrackingAnalytics.Iterate*` используют тот же pager. На следующих страницах сохраняются исходные limit, диапазон дат, IDs, network и call options; заменяется только непрозрачный cursor.

## Трекинговые ссылки и аналитика

`TrackingLinks` предоставляет `Create`, `List`, `Iterate`, `Get`, `Disable` и `Archive`. При создании `CreateTrackingLinkInput.DestinationURL` передаётся в JSON без изменений и поддерживает `WithIdempotencyKey`. Disable/archive поддерживают `WithIfMatch` и возвращают новый ETag. Изменения destination нет, потому что ссылка неизменяема.

`TrackingAnalytics` предоставляет `Summary`, `Timeseries`, `Links`, `Posts`, `Sources` и `Geo`, а также pagers для трёх списков. В request используются константы `TrackingNetwork*`; неизвестный network отклоняется до I/O. В response network остаётся обычной строкой, чтобы новый серверный ключ продолжал декодироваться. Nullable timestamps, IDs, title, filters и cursors представлены pointers. GeoJSON coordinates и feature collections представлены JSON-срезами.

В post create/update помещайте `TrackingSettings` внутрь `PostTrackingRequestOptions`. Оба bool передаются явно и имеют стандартное Go-значение `false`; SDK не добавляет tracking options и не переписывает URL публикации.

## Конкурентные изменения

Сохраняйте `Response.ETag` и передавайте через `CallOptions.IfMatch`. После `PreconditionFailedError` перечитайте ресурс и применяйте изменение к свежей версии осознанно.

## Медиа

`RawBody` подходит для одной upload-попытки, `BodyFactory` — для воспроизводимого потока. Передавайте точный multipart content type с boundary. Для download используйте `Sink`; закрывает его приложение. Для больших файлов явно увеличьте безопасный лимит ответа.

## Задания публикации

`WaitForJob` опрашивает `JobFetcher` с конечным timeout и context cancellation, возвращает `succeeded`/`partially_succeeded`, создаёт `JobFailedError` для `failed`/`cancelled` и не оставляет goroutine.

## Webhooks

`VerifyWebhook` получает исходные байты тела, timestamp и подпись `v1=<64 lowercase hex>`. Используются HMAC-SHA256 и `hmac.Equal`, проверяется временное окно. `MemoryReplayStore` безопасен для concurrency; распределённой системе следует реализовать атомарную уникальную вставку или `SET NX`.


## Проверка расписания, импорт CSV и восстановление публикаций

| Операция | SDK |
| --- | --- |
| Проверка расписания | `sdk.Calendar.GetCalendarReadiness` |
| Предпросмотр импорта | `sdk.Calendar.PreviewCalendarImport` |
| Запись импорта | `sdk.Calendar.CommitCalendarImport` |
| Восстановление копии | `sdk.Jobs.RecoverPostTarget` |

Проверка календаря за ближайшие семь дней показывает конкретные публикации под риском и действие по каждому подключению. Проверяйте состояние и данные восстановления каждой копии в постах с несколькими целями. Успешные и неопределённые отправки исключаются из восстановления.

Для импорта CSV сначала загрузите изображения в медиатеку. Передайте текст CSV и соответствие имён файлов ID загруженных изображений. Проверьте строки предпросмотра и исправьте блокирующие ошибки. Для записи в расписание передайте те же входные данные, `preview_hash` и новый `Idempotency-Key`. Изменившийся предпросмотр требует повторной проверки. Сохраняйте ключ для точного повтора запроса после обрыва связи.

Переподключение выполняется через штатный сценарий авторизации. После восстановления передайте точный `target_id` пропущенной копии. Необязательная версия поста `version` защищает от устаревшего выбора. Для отправки позже укажите будущее `scheduled_at` в формате RFC 3339. Проверяйте статус задания перед тем, как считать копию опубликованной. [Документация REST API](https://vedismm.ru/docs/api).

## Вид фотографий ВКонтакте

Необязательное строковое поле `vk_photo_layout` действует только для обычных записей в сообществах ВКонтакте с 2–10 фотографиями без других медиа. На личных страницах, в историях и других соцсетях действуют собственные правила отображения. По умолчанию для новых записей выбрана карусель (`carousel`). Для сетки укажите `grid`.

Передайте поле рядом с `media_ids` в теле запроса `POST /posts`, `PATCH /posts/{id}`, `POST /posts/constraints` или `POST /plugin-publications/drafts`. Если пропустить поле в PATCH, прежний выбор сохранится. Чтобы вернуться к карусели, передайте `vedismm.VKPhotoLayoutCarousel`.

Подставьте ID подключения и загруженных фотографий, чтобы проверить ограничения без создания записи.

```go
body := map[string]any{
	"account_ids": []int{42},
	"media_ids": []int{101, 102},
	"vk_photo_layout": vedismm.VKPhotoLayoutGrid,
}
result, err := sdk.Posts.CheckPostConstraints(ctx, vedismm.CallOptions{Body: body})
```

В ответе API выбранный вид фотографий хранится в `data.options.vk_photo_layout` для записи и в `data.vk_photo_layout` для предварительной проверки плагина. Проверка использует сохранённый выбор.

## История к записи сообщества ВК

Перед созданием черновика передайте `{"account_ids":[42],"content":"Новости","vk_story":true}` в `POST /posts/constraints`. Замените 42 на ID подключения сообщества. Поле `vk_story` верхнего уровня также принимают создание и изменение записи и создание черновика плагина. По умолчанию оно выключено. В PATCH пропуск сохраняет выбор, false отключает историю. Проверьте `options.vk_story` в записи и `vk_story` при предварительной проверке публикации.

После успешной публикации на стене каждого сообщества, в том числе по расписанию, отдельно выходит история со ссылкой на запись. Она использует первое вложение (фото или MP4), без вложений — карточку с началом текста. При ошибке проверьте статус истории отдельно. Повторять публикацию на стене не нужно. Опция недоступна для личных страниц и самостоятельных историй.

Передайте `comments_disabled_for` со значением `["vk","ok"]`, чтобы закрыть комментарии в выбранных сетях. Не добавляйте туда первый комментарий. В карусели ВК задайте по одному кадру на выбранное фото в `vk_photo_crops`, например `[{"media_id":31,"x":0,"y":0,"width":10000,"height":8000}]`. Координаты отсчитываются от левого верхнего угла в десятитысячных долях ширины и высоты исходника. Для сброса любого из списков передайте [] в PATCH.

[Справочник всех 117 методов с параметрами, правами и ответами](https://vedismm.ru/docs/api) включает аналитику записей ВК, мобильную активность, список комментариев, просмотр ветки и ответ.
