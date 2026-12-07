// Gives the web front end (bench.js) its host interface.
const { contextBridge, ipcRenderer } = require('electron');

contextBridge.exposeInMainWorld('electronHost', {
  config: () => ipcRenderer.invoke('config'),
  // Messages arrive in the order they are sent, so there is nothing to wait for.
  send: (event, payload) => {
    ipcRenderer.send('event', event, payload ?? null);
    return Promise.resolve();
  },
});
