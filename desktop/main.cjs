const { app, BrowserWindow, dialog, session } = require('electron');

const smokeTest = process.argv.includes('--smoke-test');
const serverURL = new URL(process.env.MESSENGER_URL || 'http://127.0.0.1:8025/login');
const loopback = ['127.0.0.1', 'localhost', '[::1]'].includes(serverURL.hostname);
if ((serverURL.protocol !== 'https:' && !(serverURL.protocol === 'http:' && loopback)) || serverURL.username || serverURL.password) {
  throw new Error('Use HTTPS or a local HTTP server URL without embedded credentials.');
}
if (process.env.MESSENGER_USER_DATA) app.setPath('userData', process.env.MESSENGER_USER_DATA);
app.setName('Messenger Lab');

let mainWindow;
function sameServer(value) {
  try { return new URL(value).origin === serverURL.origin; } catch { return false; }
}

async function createWindow() {
  session.defaultSession.setPermissionRequestHandler((_contents, _permission, callback) => callback(false));
  session.defaultSession.setPermissionCheckHandler(() => false);
  mainWindow = new BrowserWindow({
    width: 1320, height: 900, minWidth: 720, minHeight: 560,
    title: 'Мессенджер', backgroundColor: '#eef1f7', show: false,
    autoHideMenuBar: true,
    webPreferences: { nodeIntegration: false, contextIsolation: true, sandbox: true, webSecurity: true }
  });
  mainWindow.removeMenu();
  mainWindow.webContents.on('will-navigate', (event, url) => { if (!sameServer(url)) event.preventDefault(); });
  mainWindow.webContents.on('will-redirect', (event, url) => { if (!sameServer(url)) event.preventDefault(); });
  mainWindow.webContents.on('will-attach-webview', event => event.preventDefault());
  mainWindow.webContents.setWindowOpenHandler(({ url }) => {
    if (sameServer(url) && new URL(url).pathname.startsWith('/static/uploads/files/')) {
      mainWindow.webContents.downloadURL(url);
    }
    return { action: 'deny' };
  });
  mainWindow.once('ready-to-show', () => { if (!smokeTest) mainWindow.show(); });
  try {
    await mainWindow.loadURL(serverURL.href);
    if (smokeTest) {
      const result = await mainWindow.webContents.executeJavaScript(`({
        loginForm: !!document.querySelector('form input[name="email"]'),
        nodeUnavailable: typeof require === 'undefined' && typeof process === 'undefined',
        title: document.title
      })`);
      if (!result.loginForm || !result.nodeUnavailable) throw new Error('Desktop smoke test failed: ' + JSON.stringify(result));
      console.log('Desktop smoke test passed: login loaded, Node is isolated.');
      app.exit(0);
    }
  } catch (error) {
    if (smokeTest) { console.error(error.message); app.exit(1); return; }
    dialog.showErrorBox('Не удалось открыть мессенджер', 'Сначала запустите учебный сервер командой scripts/Start-Lab.ps1.\n\nАдрес сервера: ' + serverURL.origin);
    app.quit();
  }
}

app.whenReady().then(createWindow);
app.on('window-all-closed', () => app.quit());
