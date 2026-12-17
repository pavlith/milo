import { mount, unmount, onDestroy, type Snippet } from 'svelte';
import ContextView from './ContextView.svelte';
import { getEventPosition, type IPosition } from '../../common/dom';

export interface IContextViewProps {
    target?: HTMLElement;
    render?: Snippet;
    shadowOutline?: boolean;
}
export interface IContextMenuProps extends IContextViewProps {
    anchor: HTMLElement | null;
    render: Snippet;
}

export function useContextView(props: IContextViewProps = {}) {
    const listeners = new Set<() => void>();
    let instance: ReturnType<typeof ContextView> | undefined;
    let disposed = false;
    return {
        get view() {
            return instance?.element() ?? null;
        },
        async show(anchor: IPosition | HTMLElement, render = props.render) {
            if (disposed) throw Error('Context view has been disposed');
            if (!render) throw Error('Context view requires a Svelte snippet');
            instance ??= mount(ContextView, {
                target: props.target ?? document.body,
                props: {
                    children: render,
                    shadowOutline: props.shadowOutline,
                    onhide: () => listeners.forEach((fn) => fn()),
                },
            });
            await instance.show(anchor, render);
        },
        hide() {
            instance?.hide();
        },
        onHide(fn: () => void) {
            listeners.add(fn);
            return () => {
                listeners.delete(fn);
            };
        },
        dispose() {
            if (disposed) return;
            disposed = true;
            instance?.hide(false);
            if (instance) void unmount(instance);
            instance = undefined;
            listeners.clear();
        },
    };
}
export type IContextView = ReturnType<typeof useContextView>;
export function useContextViewEle(props?: IContextViewProps) {
    const view = useContextView(props);
    onDestroy(view.dispose);
    return view;
}
export function useContextMenu(props: IContextMenuProps) {
    const { anchor } = props;
    if (!anchor) return;
    const view = useContextView(props);
    function open(event: MouseEvent) {
        if (event.target !== event.currentTarget) return;
        event.preventDefault();
        void view.show(getEventPosition(event));
    }
    anchor.addEventListener('contextmenu', open);
    const dispose = view.dispose;
    view.dispose = () => {
        anchor.removeEventListener('contextmenu', open);
        dispose();
    };
    return view;
}
