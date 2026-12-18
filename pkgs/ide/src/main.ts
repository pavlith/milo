import { createWorkbench } from './lib';
import { browserWorkspace } from './lib/provider/browser-workspace';
import './lib/styles.css';

const app = createWorkbench(browserWorkspace(window.localStorage));
app.render(document.getElementById('app')!);

if (import.meta.hot)
    import.meta.hot.dispose(() => {
        void app.dispose();
    });
