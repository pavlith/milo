import type { Extension } from '../src/lib';
import DataSync from './DataSync.svelte';
import EditorInput from './EditorInput.svelte';
import Playground from './Playground.svelte';

export const examples: Extension[] = [
    {
        id: 'ExtendDataSync',
        views: [
            { area: 'sidebar', id: 'data-sync', title: 'Data synchronization', component: DataSync },
        ],
        commands: [
            {
                id: 'menu.dataSync',
                menu: 'File',
                title: 'Data synchronization',
                run: (bench) => bench.molecule.sidebar.setActive('data-sync'),
            },
            {
                id: 'QuickOpenFile',
                menu: 'File',
                title: 'Search files by name',
                shortcut: 'Ctrl+P',
                run: (bench) => (bench.quickOpen = true),
            },
        ],
    },
    {
        id: 'ExtendPanel',
        views: [{ id: 'editor-input', area: 'panel', title: 'Editor input', component: EditorInput }],
        commands: [
            {
                id: 'rotateGroups',
                title: 'Rotate editor groups',
                run: (bench) =>
                    bench.molecule.layout.setEditorGroupDirection((old) =>
                        old === 'vertical' ? 'horizontal' : 'vertical'
                    ),
            },
        ],
    },
    {
        id: 'ExtendsTestPane',
        views: [
            { id: 'playground', area: 'sidebar', title: 'Extension examples', component: Playground },
        ],
        activate(bench) {
            const stop = bench.molecule.editor.onOpenTab((file) =>
                bench.molecule.panel.appendOutput('Opened ' + file.path)
            );
            return () => {
                stop();
                bench.molecule.problems.remove('example');
            };
        },
    },
    {
        id: 'LocalesPlus',
        contributes: {
            languages: [
                {
                    id: 'ja',
                    name: '日本語',
                    inherit: 'en',
                    source: {
                        'menu.file': 'ファイル',
                        'menu.edit': '編集',
                        'menu.view': '表示',
                        'menu.open': '開く',
                        'menu.newFile': '新しいファイル',
                        'menu.newFolder': '新しいフォルダー',
                        'menu.settings': '設定',
                        'menu.commandPalette': 'コマンド パレット',
                        'sidebar.explore.title': 'エクスプローラー',
                        'sidebar.search.title': '検索',
                        'sidebar.explore.folders': 'フォルダー',
                        'sidebar.explore.openEditor': '開いているエディター',
                        'panel.problems.title': '問題',
                        'panel.output.title': '出力',
                        'notification.title': '通知',
                    },
                },
            ],
        },
    },
];
