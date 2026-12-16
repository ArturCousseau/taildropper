import './style.css';

import {AddPaths, Close, Devices, Paste, SelectFiles} from '../wailsjs/go/main/App';
import {Environment, OnFileDrop, WindowCenter, WindowSetSize} from '../wailsjs/runtime/runtime';

const SIZES = {
    drop: [480, 340],
    pick: [720, 460],
};
// How often the device list is refreshed while it is shown, to catch devices
// going online or offline.
const REFRESH_MS = 5000;

const dropView = document.getElementById('drop');
const pickView = document.getElementById('pick');
const filesEl = document.getElementById('files');
const devicesEl = document.getElementById('devices');

// Files queued for sending, keyed by path so the same file is added once.
const files = new Map();

let devices = {owner: '', devices: []};
let devicesError = '';
let selectedID = '';
let step = 'drop';
let refreshTimer = 0;

const ICONS = {
    computer: '<rect x="3" y="4" width="18" height="12" rx="1.5"/><path d="M9 20h6M12 16v4"/>',
    phone: '<rect x="7" y="3" width="10" height="18" rx="2"/><path d="M11 18h2"/>',
};

function osIcon(os) {
    const kind = ['android', 'iOS'].includes(os) ? 'phone' : 'computer';
    const t = document.createElement('template');
    t.innerHTML = `<svg class="os-icon" viewBox="0 0 24 24">${ICONS[kind]}</svg>`;
    const svg = t.content.firstChild;
    svg.setAttribute('aria-label', os);
    return svg;
}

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
    const el = document.getElementById(step === 'drop' ? 'drop-status' : 'pick-status');
    el.textContent = text;
    el.classList.toggle('error', isError);
}

// Steps

function showStep(next) {
    if (next === step) {
        return;
    }
    step = next;
    dropView.hidden = step !== 'drop';
    pickView.hidden = step !== 'pick';
    WindowSetSize(...SIZES[step]);
    WindowCenter();

    clearInterval(refreshTimer);
    if (step === 'pick') {
        loadDevices();
        refreshTimer = setInterval(loadDevices, REFRESH_MS);
    }
}

// Files

function renderFiles() {
    filesEl.replaceChildren();
    for (const item of files.values()) {
        const li = document.createElement('li');
        li.className = 'file';
        li.title = item.path;

        const text = document.createElement('div');
        text.className = 'file-text';
        const name = document.createElement('div');
        name.className = 'file-name';
        name.textContent = item.name;
        const meta = document.createElement('div');
        meta.className = 'file-meta';
        meta.textContent = item.kind === 'file'
            ? formatSize(item.size)
            : `${item.kind === 'text' ? 'Pasted text' : 'Pasted image'}, ${formatSize(item.size)}`;
        text.append(name, meta);

        const remove = document.createElement('button');
        remove.className = 'file-remove';
        remove.type = 'button';
        remove.title = 'Remove';
        remove.textContent = '×';
        remove.addEventListener('click', () => {
            files.delete(item.path);
            update();
        });

        li.append(text, remove);
        filesEl.append(li);
    }
}

function update() {
    renderFiles();
    showStep(files.size > 0 ? 'pick' : 'drop');
}

function add(result) {
    for (const item of result.items ?? []) {
        files.set(item.path, item);
    }
    update();
    const skipped = result.skipped ?? [];
    if (skipped.length > 0) {
        setStatus(`Skipped (folders can't be sent): ${skipped.join(', ')}`, true);
    }
}

async function run(action) {
    try {
        add(await action());
    } catch (err) {
        setStatus(String(err), true);
    }
}

// Devices

async function loadDevices() {
    try {
        devices = await Devices();
        devicesError = '';
    } catch (err) {
        devicesError = String(err);
    }
    const selected = devices.devices.find((d) => d.id === selectedID);
    if (!selected?.canReceive) {
        selectedID = '';
    }
    renderDevices();
}

function renderDevices() {
    devicesEl.replaceChildren();

    if (devicesError) {
        const box = document.createElement('div');
        box.className = 'devices-error';
        const msg = document.createElement('p');
        msg.textContent = devicesError;
        const retry = document.createElement('button');
        retry.className = 'button';
        retry.type = 'button';
        retry.textContent = 'Try Again';
        retry.addEventListener('click', loadDevices);
        box.append(msg, retry);
        devicesEl.append(box);
        return;
    }

    if (devices.owner) {
        const header = document.createElement('h2');
        header.textContent = devices.owner;
        devicesEl.append(header);
    }

    for (const d of devices.devices) {
        const row = document.createElement('div');
        row.className = 'device';
        row.setAttribute('role', 'option');
        row.setAttribute('aria-selected', String(d.id === selectedID));
        row.setAttribute('aria-disabled', String(!d.canReceive));
        row.dataset.id = d.id;
        row.title = d.canReceive ? '' : d.online ? "Can't receive files" : 'Offline';

        const line = document.createElement('div');
        line.className = 'device-line';
        const dot = document.createElement('span');
        dot.className = d.online ? 'dot online' : 'dot';
        const name = document.createElement('span');
        name.className = 'device-name';
        name.textContent = d.name;
        line.append(dot, name, osIcon(d.os));

        const ip = document.createElement('div');
        ip.className = 'device-ip';
        ip.textContent = d.ip;

        row.append(line, ip);
        if (d.canReceive) {
            row.addEventListener('click', () => select(d.id));
            row.addEventListener('dblclick', send);
        }
        devicesEl.append(row);
    }

    if (devices.devices.length === 0) {
        const empty = document.createElement('p');
        empty.className = 'devices-error';
        empty.textContent = 'No other devices on your tailnet.';
        devicesEl.append(empty);
    }
}

function select(id) {
    selectedID = id;
    for (const row of devicesEl.querySelectorAll('.device')) {
        row.setAttribute('aria-selected', String(row.dataset.id === id));
    }
    devicesEl.querySelector('[aria-selected="true"]')?.scrollIntoView({block: 'nearest'});
    const d = devices.devices.find((d) => d.id === id);
    setStatus(d ? `Press Enter to send to ${d.name}` : '');
}

// moveSelection selects the next (+1) or previous (-1) device that can
// receive files.
function moveSelection(dir) {
    const choices = devices.devices.filter((d) => d.canReceive);
    if (choices.length === 0) {
        return;
    }
    const i = choices.findIndex((d) => d.id === selectedID);
    let next;
    if (i === -1) {
        next = dir > 0 ? 0 : choices.length - 1;
    } else {
        next = Math.min(Math.max(i + dir, 0), choices.length - 1);
    }
    select(choices[next].id);
}

function send() {
    const d = devices.devices.find((d) => d.id === selectedID);
    if (!d || files.size === 0) {
        return;
    }
    // Sending is step 3 of the spec.
    setStatus(`Sending is not implemented yet (${files.size} file${files.size === 1 ? '' : 's'} to ${d.name})`);
}

// Input

OnFileDrop((x, y, paths) => run(() => AddPaths(paths)), true);

document.getElementById('select').addEventListener('click', () => run(SelectFiles));
document.getElementById('add').addEventListener('click', () => run(SelectFiles));

document.addEventListener('keydown', (event) => {
    const mod = event.metaKey || event.ctrlKey;
    if (event.key === 'Escape') {
        event.preventDefault();
        Close();
    } else if (mod && event.key.toLowerCase() === 'v') {
        event.preventDefault();
        run(Paste);
    } else if (step === 'pick' && event.key === 'ArrowDown') {
        event.preventDefault();
        moveSelection(1);
    } else if (step === 'pick' && event.key === 'ArrowUp') {
        event.preventDefault();
        moveSelection(-1);
    } else if (step === 'pick' && event.key === 'Enter') {
        event.preventDefault();
        send();
    }
});

Environment().then((env) => {
    document.body.classList.add(env.platform);
    if (env.platform === 'darwin') {
        for (const el of document.querySelectorAll('.paste-key')) {
            el.textContent = '⌘V';
        }
    }
});

// Load devices early so the list is ready when the first file comes in.
loadDevices();
