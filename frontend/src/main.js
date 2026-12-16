import './style.css';

import {AddPaths, Close, Paste, SelectFiles} from '../wailsjs/go/main/App';
import {Environment, OnFileDrop} from '../wailsjs/runtime/runtime';

const filesEl = document.getElementById('files');
const statusEl = document.getElementById('status');

// Files queued for sending, keyed by path so the same file is added once.
const files = new Map();

function formatSize(bytes) {
    const units = ['B', 'KB', 'MB', 'GB'];
    let n = bytes;
    let i = 0;
    while (n >= 1000 && i < units.length - 1) {
        n /= 1000;
        i++;
    }
    return `${i === 0 ? n : n.toFixed(1)} ${units[i]}`;
}

function setStatus(text, isError = false) {
    statusEl.textContent = text;
    statusEl.classList.toggle('error', isError);
}

function render() {
    filesEl.replaceChildren();
    for (const item of files.values()) {
        const li = document.createElement('li');
        li.className = 'file';

        const name = document.createElement('span');
        name.className = 'file-name';
        name.textContent = item.name;
        name.title = item.path;

        const meta = document.createElement('span');
        meta.className = 'file-meta';
        meta.textContent = item.kind === 'file'
            ? formatSize(item.size)
            : `${item.kind}, ${formatSize(item.size)}`;

        const remove = document.createElement('button');
        remove.className = 'file-remove';
        remove.type = 'button';
        remove.title = 'Remove';
        remove.textContent = '×';
        remove.addEventListener('click', () => {
            files.delete(item.path);
            render();
        });

        li.append(name, meta, remove);
        filesEl.append(li);
    }
    filesEl.hidden = files.size === 0;
}

function add(result) {
    for (const item of result.items ?? []) {
        files.set(item.path, item);
    }
    render();
    const skipped = result.skipped ?? [];
    if (skipped.length > 0) {
        setStatus(`Skipped (folders can't be sent): ${skipped.join(', ')}`, true);
    } else if (files.size > 0) {
        setStatus(`${files.size} file${files.size === 1 ? '' : 's'} ready`);
    }
}

async function run(action) {
    try {
        add(await action());
    } catch (err) {
        setStatus(String(err), true);
    }
}

OnFileDrop((x, y, paths) => run(() => AddPaths(paths)), true);

document.getElementById('select').addEventListener('click', () => run(SelectFiles));

document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') {
        event.preventDefault();
        Close();
        return;
    }
    const mod = event.metaKey || event.ctrlKey;
    if (mod && event.key.toLowerCase() === 'v') {
        event.preventDefault();
        run(Paste);
    }
});

Environment().then((env) => {
    document.body.classList.add(env.platform);
    if (env.platform === 'darwin') {
        document.getElementById('paste-key').textContent = '⌘V';
    }
});
