import type { Locale, Status } from "./client";

const labels = {
    mail: ["Mail", "Почта"],
    inbox: ["Inbox", "Входящие"],
    message: ["Message", "Письмо"],
    accounts: ["Accounts", "Аккаунты"],
    synchronization: ["Synchronization", "Синхронизация"],
    appearance: ["Appearance", "Внешний вид"],
    developers: ["Developer tools", "Инструменты разработчика"],
    settings: ["Mail Settings", "Настройки почты"],
    add: ["Add account", "Добавить аккаунт"],
    manage: ["Manage account", "Управление аккаунтом"],
    edit: ["Edit connection", "Изменить подключение"],
    changePassword: ["Change password", "Изменить пароль"],
    address: ["Email address", "Адрес почты"],
    password: ["Password", "Пароль"],
    newPassword: ["New password", "Новый пароль"],
    server: ["IMAP server", "Сервер IMAP"],
    advanced: ["Advanced", "Дополнительно"],
    tlsPort: ["TLS port", "Порт TLS"],
    username: ["Username", "Имя пользователя"],
    usernameDefault: ["Defaults to the email address.", "По умолчанию используется адрес почты."],
    save: ["Save account", "Сохранить аккаунт"],
    saveConnection: ["Save connection", "Сохранить подключение"],
    savePassword: ["Save password", "Сохранить пароль"],
    storageReady: ["System password storage is available.", "Системное хранилище паролей доступно."],
    storageUnavailable: [
        "System password storage is unavailable or locked.",
        "Системное хранилище паролей недоступно или заблокировано.",
    ],
    noAccounts: ["No accounts configured.", "Нет настроенных аккаунтов."],
    noFolders: [
        "No cached folders. Synchronize this account to load Inbox.",
        "Нет локальных папок. Синхронизируйте аккаунт, чтобы загрузить входящие.",
    ],
    folderMissing: ["This folder is unavailable.", "Папка недоступна."],
    noMessages: ["This folder is empty.", "В этой папке нет писем."],
    noMatches: ["No messages match your search.", "По запросу ничего не найдено."],
    account: ["Account", "Аккаунт"],
    folder: ["Folder", "Папка"],
    folders: ["Folders", "Папки"],
    older: ["More messages", "Ещё письма"],
    moreAccounts: ["More accounts", "Ещё аккаунты"],
    moreFolders: ["More folders", "Ещё папки"],
    refresh: ["Refresh local data", "Обновить локальные данные"],
    retry: ["Retry", "Повторить"],
    loading: ["Loading…", "Загрузка…"],
    connectFailed: ["Could not connect to Mail.", "Не удалось подключиться к почте."],
    accountsFailed: ["Could not load accounts.", "Не удалось загрузить аккаунты."],
    foldersFailed: ["Could not load folders.", "Не удалось загрузить папки."],
    messagesFailed: ["Could not load messages.", "Не удалось загрузить письма."],
    messageFailed: ["Could not read the message.", "Не удалось прочитать письмо."],
    openFailed: ["Could not open the selected item.", "Не удалось открыть выбранный элемент."],
    statusFailed: ["Could not read synchronization status.", "Не удалось получить состояние синхронизации."],
    search: ["Search sender or subject", "Поиск по отправителю или теме"],
    noSubject: ["(No subject)", "(Без темы)"],
    unknownSender: ["Unknown sender", "Неизвестный отправитель"],
    unread: ["Unread", "Непрочитанное"],
    emptyBody: ["No plaintext content is available.", "Текстовая версия письма недоступна."],
    sync: ["Sync Inbox", "Синхронизировать входящие"],
    cancelSync: ["Cancel sync", "Отменить синхронизацию"],
    syncHelp: [
        "Synchronization fetches the latest Inbox messages. Cached messages remain available during sync.",
        "Синхронизация загружает последние входящие письма. Локальные письма остаются доступными.",
    ],
    syncRunning: ["Syncing Inbox…", "Синхронизация входящих…"],
    syncDone: ["Inbox synced.", "Входящие синхронизированы."],
    syncFailed: ["Inbox synchronization failed.", "Не удалось синхронизировать входящие."],
    syncCancelled: ["Sync cancelled.", "Синхронизация отменена."],
    syncIdle: ["No synchronization in progress.", "Синхронизация не выполняется."],
    syncStartFailed: [
        "Could not start synchronization. Check credential storage and try again.",
        "Не удалось запустить синхронизацию. Проверьте хранилище паролей и повторите попытку.",
    ],
    cancelFailed: ["Could not cancel synchronization.", "Не удалось отменить синхронизацию."],
    lastSync: ["Last successful sync", "Последняя успешная синхронизация"],
    noLastSync: ["No successful sync recorded", "Успешная синхронизация ещё не зарегистрирована"],
    saving: ["Saving…", "Сохранение…"],
    accountSaved: ["Account saved.", "Аккаунт сохранён."],
    connectionSaved: ["Connection saved.", "Подключение сохранено."],
    passwordSaved: ["Password updated.", "Пароль изменён."],
    saveFailed: ["Could not save the account.", "Не удалось сохранить аккаунт."],
    connectionFailed: ["Could not save the connection.", "Не удалось сохранить подключение."],
    passwordFailed: ["Could not update the password.", "Не удалось изменить пароль."],
    invalidConnection: [
        "Enter a valid address, IMAP server, port and username.",
        "Укажите корректные адрес, сервер IMAP, порт и имя пользователя.",
    ],
    invalidPassword: [
        "Enter a password of up to 512 bytes without line breaks.",
        "Введите пароль до 512 байт без переносов строк.",
    ],
    duplicate: ["This IMAP account is already configured.", "Этот аккаунт IMAP уже настроен."],
    missing: ["The IMAP account is no longer available.", "Аккаунт IMAP больше недоступен."],
    tlsFailed: [
        "Could not establish a verified TLS connection to the IMAP server.",
        "Не удалось установить проверенное TLS-соединение с сервером IMAP.",
    ],
    loginFailed: [
        "IMAP sign-in failed. Check the username and password.",
        "Вход в IMAP не удался. Проверьте имя пользователя и пароль.",
    ],
    snapshotFailed: ["Could not read a complete Inbox snapshot.", "Не удалось полностью получить входящие письма."],
    alreadyRunning: [
        "An Inbox sync is already running for this account.",
        "Для этого аккаунта уже выполняется синхронизация.",
    ],
    timedOut: ["The operation timed out.", "Истекло время ожидания операции."],
    density: ["Message list density", "Плотность списка писем"],
    compact: ["Compact", "Компактная"],
    comfortable: ["Comfortable", "Удобная"],
    densityFailed: ["Could not update message list density.", "Не удалось изменить плотность списка писем."],
    demo: ["Create demo mailbox", "Создать демонстрационный ящик"],
    demoHelp: [
        "Adds a local example account with sample messages.",
        "Добавляет локальный учебный аккаунт с примерами писем.",
    ],
    demoDone: ["Demo mailbox is ready.", "Демонстрационный ящик готов."],
    demoFailed: ["Could not create the demo mailbox.", "Не удалось создать демонстрационный ящик."],
} as const;

export type Label = keyof typeof labels;
export type Translate = (key: Label) => string;

export function translator(locale: Locale): Translate {
    return (key) => labels[key][locale === "ru" ? 1 : 0];
}

export const addressLabel = (t: Translate, address: string) => address || t("unknownSender");
export const folderLabel = (t: Translate, name: string) => (name === "INBOX" ? t("inbox") : name);

export function dateFormatter(locale: Locale, compact = false) {
    const formatter = new Intl.DateTimeFormat(locale, { dateStyle: compact ? "short" : "medium", timeStyle: "short" });
    return (seconds: number) => (seconds ? formatter.format(seconds * 1000) : "");
}

const jobErrors: Readonly<Record<string, Label>> = {
    "invalid IMAP account settings": "invalidConnection",
    "IMAP account already exists": "duplicate",
    "IMAP account not found": "missing",
    "mail credentials unavailable": "storageUnavailable",
    "could not establish a verified TLS connection to the IMAP server": "tlsFailed",
    "IMAP sign-in failed": "loginFailed",
    "could not read a complete IMAP inbox snapshot": "snapshotFailed",
    "IMAP sync already running for this account": "alreadyRunning",
    "Mail operation timed out": "timedOut",
};

export function jobLabel(status: Status | undefined): Label {
    if (!status?.kind || !status.state) return "syncIdle";
    if (status.state === "running") return status.kind === "sync" ? "syncRunning" : "saving";
    if (status.state === "cancelled") return "syncCancelled";
    if (status.state === "failed") {
        return (
            jobErrors[status.error ?? ""] ??
            ({
                sync: "syncFailed",
                add: "saveFailed",
                update: "connectionFailed",
                password: "passwordFailed",
            }[status.kind] as Label)
        );
    }
    const completed = {
        sync: "syncDone",
        add: "accountSaved",
        update: "connectionSaved",
        password: "passwordSaved",
    } as const;
    return completed[status.kind];
}
