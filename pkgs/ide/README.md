# @pavlith/ide

IDE — встраиваемая IDE на Svelte 5. Пакет входит в корневой pnpm workspace Milo. `src/runtime/` содержит универсальные реестры и lifecycle редакторов, `src/desktop/` — используемую Milo Desktop оболочку, `src/shared/` — presentation context. `src/lib/` пока сохраняет отдельный файловый facade Monaco; `src/app/` — его браузерный адаптер.
Код использует Svelte 5 runes, TypeScript, Vite, Tailwind CSS, shadcn-svelte, PaneForge и Monaco Editor.
Таблицы переводов и данные тем из Molecule перенесены в `assets/locales` и `assets/themes`.

Публичные `@pavlith/ide/runtime/*`, `desktop/components/*`, `presentation/*` и `layout/renderer` позволяют хосту использовать оболочку без Monaco, Wails и сервисов Milo. Хост передаёт переводы, хранилище, native controls и trusted contributions. Сессии, preview/pinned tabs, dirty-close и owner cleanup используют перенесённую реализацию Milo; вложенная topology сохраняет группы и измеренные размеры. Публикация в npm и объединение с файловым facade ещё не завершены.

Проверки из корня: `task ide:check`, `task ide:test`, `task ide:build`, `task ide:test:browser`; проверка внешнего потребителя tarball — `task ide:test:package`; полный цикл — `task ide:verify`. Пакетные зависимости устанавливаются только из корневого workspace.

## Структура проекта

`src/main.ts` монтирует IDE, а `src/app/browser-workspace.ts` связывает её с браузерным хранилищем. Публичный API библиотеки собран в [src/lib/index.ts](src/lib/index.ts). Стили пакета экспортируются через `@pavlith/ide/style.css`.

| Каталог в `src/lib` | Ответственность |
| --- | --- |
| `typings/` | Типы идентификаторов и атрибутов Svelte, `LiteralUnion` и флаг разработки Vite |
| `common/` | DOM, стили, типизированные события, дерево и преобразование данных |
| `i18n/` | Сервис локализации, наследование словарей и компонент `Localize` |
| `icons/` | Codicons из Monaco, реестр тем и выбор значков файлов и папок |
| `core/` | Создание и освобождение экземпляра, контекст Svelte, события и сборка API |
| `workspace/` | Документы и каталоги, сохранённый текст, операции над файлами и импорт |
| `workbench/` | Компоновка IDE, состояние открытых вкладок и панелей, диалоги и уведомления |
| `editor/` | Группы редакторов, интеграция Monaco, модели документов и команды вкладок |
| `explorer/` | Дерево файлов, список открытых редакторов и структура документа |
| `commands/` | Реестр команд, меню, горячие клавиши и быстрый поиск файлов |
| `search/` | Поиск и замена по содержимому |
| `settings/` | Настройки, темы и языковые пакеты |
| `extensions/` | Регистрация и выгрузка расширений, их команд и представлений |
| `components/` | Общие элементы интерфейса и компоненты shadcn-svelte в `ui/` |

Компонент, его состояние на runes и методы сервиса хранятся рядом в каталоге соответствующей функции. Файл [core/api.ts](src/lib/core/api.ts) объединяет сервисы в `app.api`. Внутри библиотеки модули импортируют зависимости напрямую. Внешние приложения используют публичную точку входа.

В `components/ui/` лежат примитивы shadcn-svelte. Компоненты библиотеки сгруппированы в `components/data/`, `forms/`, `layout/`, `navigation/` и `overlay/`. Общий `PickerDialog` задаёт поведение палитры команд, поиска файлов и быстрого выбора. Оболочка использует `workbench/chrome/`, `workbench/panels/` и `workbench/dialogs/`. Редактор Monaco и иконки экспортируются через `components` и хранятся в своих модулях.

Файлы `tests/` и `examples/` лежат отдельно от приложения. Примеры не подключены к запуску IDE. Сборка записывается в `dist/`.

## Публичные точки входа

| Точка входа пакета | Как использовать |
| --- | --- |
| `@pavlith/ide/typings` | Импортируйте `LiteralUnion`, `HTMLElementProps` и `UniqueId` как типы. Флаг `__DEVELOPMENT__` экспортируется из модуля и получает значение из `import.meta.env.DEV`. |
| `@pavlith/ide/common` | `TreeViewUtil` индексирует узлы по идентификатору. Для событий конкретного рабочего пространства используйте `app.api.event`. |
| `@pavlith/ide/workbench` | Экспортирует части оболочки. Редактор и приветствие находятся в `editor/`, поиск в `search/`, настройки в `settings/`, проводник в `explorer/`, меню в `commands/`. |
| `@pavlith/ide/ui` | Примитивы shadcn-svelte для приложений и расширений. |
| `@pavlith/ide/components` | Общие компоненты Svelte, типы их параметров и составные элементы shadcn-svelte. Для отдельного дерева передайте `TreeView` данные через `data`, для редактора передайте `MonacoEditor` параметры через `options`. |
| `@pavlith/ide/extensions` | `defaultExtensions` загружаются при создании оболочки. Запись в `workspace.extensions` с таким же идентификатором заменяет встроенную регистрацию. Поле `disable` отключает регистрацию. Базовые словари и темы доступны ещё до загрузки расширений. |
| `@pavlith/ide/i18n` | В компонентах IDE используйте `Localize` или `useWorkbench().i18n`. Вне компонентов вызывайте `app.api.i18n.localize`. Отдельный экспорт `localize` использует собственный экземпляр сервиса. Событие `onChange` передаёт идентификаторы предыдущего и нового языка. |
| `@pavlith/ide/icons` | `Icon` принимает имя Codicon или компонент Svelte. `FileIcon` учитывает цветовую тему, тип узла, имя файла, расширение и язык. Свою тему можно зарегистрировать через `contributes.iconThemes`. |
| `@pavlith/ide/monaco` | API редактора, `Action2`, `KeyChord` и API быстрого выбора. |
| `@pavlith/ide/provider` | Императивный `createWorkbench()` и компонент `Provider`, который управляет монтированием и освобождением экземпляра. |
| `@pavlith/ide/svelte` | Контекст IDE и функции монтирования Svelte, которые заменяют адаптер `src/react`. |
| `@pavlith/ide/style.css` | Стили оболочки, токены Tailwind и стили компонентов. |

Визуальные расширения принимают компоненты Svelte и сниппеты. У `useContextMenu` и `useContextView` освобождайте ресурсы методом `dispose()`. При создании через `useContextViewEle` Svelte вызывает его при уничтожении компонента. Для подписок используйте `app.api.event.on()` и возвращаемую функцию освобождения.

Темы и язык интерфейса переключаются без перезагрузки. В панели уведомлений нет старого запроса на перезагрузку при смене языка.

## Запуск

Из корня репозитория выполните команды.

```sh
pnpm install --frozen-lockfile
pnpm --filter @pavlith/ide dev
```

При первом запуске рабочая область пуста. Сохранение записывает снимок в
`localStorage` текущего сайта. Оно не меняет исходники на диске. При выборе файла или каталога через меню File
IDE помещает текстовые копии в это же хранилище. При совпадении имён создаётся
другая копия с числовым суффиксом. Не выбирайте каталоги с приватными данными.
Большие проекты могут превысить квоту браузера. Несколько вкладок
браузера используют одно хранилище, без синхронизации между вкладками.

## Рабочая область

Встроенные команды работают без загрузки расширений из `examples/`. Меню, палитра и клавиатура используют общий список команд. Через API он доступен в `app.api.monacoService.commandService`.

| Сочетание | Действие |
| --- | --- |
| Ctrl+P | Поиск файла по пути |
| Ctrl+Shift+P | Палитра команд |
| Ctrl+Shift+F | Поиск и замена по проекту |
| Ctrl+B | Боковая панель |
| Ctrl+J | Нижняя панель |
| Ctrl+, | Настройки |
| Ctrl+S | Сохранение активного документа |
| Ctrl+Shift+S | Сохранение всех документов |

На macOS вместо Ctrl используется Cmd. Некоторые сочетания браузер может оставить за собой.

Команда Edit settings.json открывает виртуальный документ настроек. При сохранении IDE проверяет имена и типы полей, тему, язык и размер шрифта. Настройки хранятся отдельно от файлов проекта, включая одноимённый файл `settings.json`.

Проводник показывает открытые вкладки, папки и структуру текущего файла. Встроенное распознавание символов использует шаблоны для заголовков Markdown и объявлений в коде. Чтобы подключить собственный анализатор, задайте `app.api.explorer.outlineProvider`.

## Подключение

Пакет поставляет исходники Svelte 5 и CSS для обработки в приложении на Vite с Svelte и Tailwind CSS. Приложение импортирует `createWorkbench` из `@pavlith/ide` и подключает `@pavlith/ide/style.css`. Внутри этого проекта те же точки входа доступны как `./lib` и `./lib/styles.css` из `src/main.ts`.

У контейнера должна быть задана высота. Для декларативного подключения создайте
один `Provider` на рабочую область и передайте ему `config` либо готовый экземпляр
`instance`. На более низком уровне можно передать `WorkbenchState` напрямую через
`<Workbench {bench} />`. При замене экземпляра перемонтируйте компонент через
`{#key bench}`. Monaco использует браузерные API и общую тему для всех редакторов страницы.

## Жизненный цикл и сервисы

Можно создать экземпляр до монтирования и подписаться на события. Подписки и реестр
расширений принадлежат конкретному экземпляру. Внутри дочернего компонента Svelte
вызовите `useWorkbench()` при инициализации для доступа к тому же API.

`onBeforeInit` срабатывает перед монтированием, `onBeforeLoad` перед регистрацией
расширений. При закрытии вызовите `await app.dispose()`. Для досрочной отмены
подписки вызовите функцию, которую вернул метод регистрации события.

`app.api.extension.registerAction()` принимает команду или класс `Action2`.
У `Action2.run()` первым аргументом приходит `WorkbenchState`. Для встроенных
действий можно вызвать `app.api.monacoService.commandService.executeCommand()`.
Провайдеры быстрого выбора регистрируются через
`app.api.monacoService.quickAccess.register()` и открываются через `show(prefix)`.

Для собственного расширения передайте `views`, `commands`, `editors` или
`contributes.languages`. В поле `menu` команды укажите `File`, `Edit` или `View`.
Диагностику публикуйте через `app.api.problems.add(sourceId, items)`.
Для удаления только своих сообщений используйте `app.api.problems.remove(sourceId)`.

## Переход с React

| Прежняя часть Molecule | Svelte |
| --- | --- |
| Provider и контейнер сервисов | `createWorkbench(target, workspace)`, `app.bench` и `app.dispose()` |
| React connect, состояние контроллеров | Поля классов на `$state`, вычисления на `$derived`, подписки в `$effect` |
| Вкладки и группы | `bench.open`, `split`, `jump`, `requestClose`, `save` и `saveAll` |
| Проводник и поиск | `bench.files`, `directories`, `change`, `search` и `matches` |
| Настройки и локализация | `bench.prefs` и `bench.prefs.t(key)` |
| Панели и сообщения | `bench.showPanel`, `notify`, `output`, `notices` и `problems` |
| Расширения | `bench.extensions.load(extension, bench)` и `unload(id)` |
| UI | Экспорты `component` из `src/lib/components/index.ts` |

Расширение может регистрировать команды, представления и редакторы документов.
Представление получает `bench`, редактор дополнительно получает `group` и `file`.
Функция `activate` может вернуть обработчик освобождения ресурсов. При выгрузке
расширения реестр вызывает его и удаляет зарегистрированные элементы.

Адаптер приложения отвечает за постоянное хранение. Для записи текста передайте
`save(file)`. При ошибке выбросите исключение или отклоните Promise. Для создания,
переименования и удаления реализуйте `change(event)`. Он может вернуть Promise.
При создании файла в `event.value` передаётся начальный текст. Изменения структуры
применяются после успешного ответа. Без обработчика структура меняется в памяти.
Подключение к Wails и сервисам Milo в браузерной точке входа отсутствует.

## Границы переноса

Публичный API является самостоятельным Svelte API; совместимость с исходным Molecule не поддерживается. Получить сервисы можно через
`app.api` или через `useWorkbench()` при инициализации дочернего компонента IDE.
Метод `render` принимает DOM-контейнер. Для визуальных расширений
используйте компоненты Svelte. События вкладок передают объекты документа и группы.
Часть методов старых сервисов отсутствует, JSX требует переноса. Локализация охватывает
ключи исходных словарей, часть новых подписей пока на английском. Цвета оболочки
берутся из текущей темы. Подсветка файлов
Svelte использует режим HTML без Svelte Language Server.

## Runtime lifecycle

`createWorkbench(config)` returns a `WorkbenchRuntime` with `api: WorkbenchAPI`.
Svelte descendants access the same API with `useWorkbench()`.
Each workbench owns an AbortSignal and a LIFO cleanup scope:

```ts
const app = createWorkbench({ name: 'Example', files: [] });
app.api.onDispose(() => { /* release host resource */ });
await app.dispose();
```

An extension may use its second activation argument to register its own cleanup and observe cancellation. Its scope is disposed on unload, activation failure or workbench disposal. This is a trusted extension API, not a sandbox.

A disposed runtime cannot be mounted again. Global event buses and controller adapters are not part of the public API.

## API первой версии

Используйте именованные экспорты из `@pavlith/ide`: `createWorkbench`, `WorkbenchRuntime`, `WorkbenchAPI`, `WorkbenchState`, `useWorkbench`, `Events`, `EditorState`, `DiagnosticsState`, `Command`, `Extension`, `Document`, `Workspace`, `ColorTheme` и `ThemeSource`. Контракты принадлежат функциональным модулям. Старые контроллеры, модели Molecule и глобальные события удалены; отдельного контейнера сервисов больше нет.

## Theme selection and Monaco ownership

`settings.theme` selects the shell; `settings.editorTheme` selects a separate editor
palette, or follows the shell when empty. `system` tracks the system light/dark
preference. `settings.density` accepts `compact`, `comfortable` or `touch`.
JSON themes load on demand. Custom trusted contributions can supply a `ColorTheme`
with an optional `load(signal)` returning colors/rules; registration cleanup aborts
stale requests. Headless callers can await `bench.themes.loadSelected()`.

Monaco has a page-global theme. The last focused IDE owns its palette; changing an
inactive IDE's settings does not steal ownership. Disposing the active participant
restores a live participant's palette. Shell colors remain scoped. This policy
covers IDEs sharing this module; external direct Monaco theme calls require host
coordination. [Theme stage and verification](../../docs/stages/desktop/ide.md#ide05--theme-foundation-in-progress)

User themes can be imported and removed in Settings. Supply host storage to retain
them between sessions:

```ts
const app = createWorkbench({
    name: 'Example', files: [],
    themeStorage: {
        initial: savedThemeSnapshot, // undefined, or a validated version-1 snapshot
        save: (snapshot, signal) => host.saveThemesAtomically(snapshot, signal),
    },
});
```

The host loads `initial` before creating the runtime and atomically replaces the
snapshot before resolving `save`. A failed write must retain prior durable data.
Without `save`, imported themes last for this session; the UI states this explicitly.
Unknown snapshot versions fail before writes. Imports accept strict JSON with HEX
colors and scoped foreground/font-style rules; external includes, JSONC and remote
loaders are unsupported. The limits are 2 MiB per file, 64 themes and 8 MiB per
snapshot. The API also exposes `userThemes.import(json, fallbackName)` and
`userThemes.remove(id)`. Import does not change selection through the API; Settings
selects the imported shell theme. Removing a selected theme resets its selection.

## Layout persistence

Supply `layoutStorage: { initial, save(snapshot, signal) }` in Workspace to persist
shell layout. `initial` is undefined or a version-1 WorkbenchLayoutSnapshot; unknown
schemas or region topology fail before any write. The host atomically replaces
its stored snapshot before resolving `save`. Without it, layout is session-only.

`api.layout.snapshot()` captures the logical shell with measured sizes and selected
views. `api.layout.restore(snapshot)` validates before changing state. Automatic
writes debounce, serialize and keep failed changes available for retry. Settings
exposes save/reset; hosts can `await api.layout.flush()` before graceful shutdown
and inspect its boolean result. Disposing cancels pending background work.

PaneForge resize and programmatic size changes flow back to the shell model.
Hidden regions retain their shares, and panel maximization keeps editors mounted.
Pixel inputs normalize to measured percentages. Open documents, arbitrary nested
editor groups and durable editor view state are not part of this shell snapshot.
