package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
)

const htmlPage = `
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<title>Bell ringer VEZÉRLŐ</title>
<style>
    body { background: #0a0a0f; color: #d0b3ff; font-family: Arial, sans-serif; text-align: center; margin: 0; padding-bottom: 80px; }
    h1 { color: #bb86fc; padding: 20px; }
    .container { display: flex; flex-wrap: wrap; justify-content: center; gap: 15px; padding: 10px; }
    .card { background: #12121a; border: 1px solid #7c3aed; border-radius: 10px; padding: 20px; width: 320px; box-shadow: 0 0 15px #7c3aed44; }
    h3 { border-bottom: 1px solid #7c3aed; padding-bottom: 10px; margin-top: 0; }
    button { background: #1a1a2e; color: #bb86fc; border: 1px solid #7c3aed; padding: 10px; margin: 5px 0; cursor: pointer; width: 100%; border-radius: 5px; transition: 0.2s; }
    button:hover { background: #7c3aed; color: white; }
    input { background: black; color: #bb86fc; border: 1px solid #7c3aed; padding: 8px; width: calc(100% - 20px); margin-bottom: 10px; border-radius: 5px; }
    .panic-btn { position: fixed; bottom: 20px; right: 20px; width: 60px; height: 60px; background: red; color: white; border: none; border-radius: 50%; font-size: 14px; font-weight: bold; cursor: pointer; box-shadow: 0 0 15px red; z-index: 9999; transition: 0.3s; }
    .panic-btn:hover { background: darkred; transform: scale(1.1); box-shadow: 0 0 25px red; }
    .time-item { display: flex; justify-content: space-between; align-items: center; background: #1a1a2e; margin: 5px 0; padding: 5px 10px; border-radius: 4px; }
    .small-btn { width: auto; padding: 5px 10px; font-size: 12px; margin: 0; background: #321d52; }
    .day-selector { display: flex; flex-wrap: wrap; justify-content: center; gap: 5px; margin-bottom: 10px; }
    .day-btn { width: 40px; padding: 8px 0; font-size: 12px; }
    .active-day { background: #7c3aed; color: white; }
    #status { text-align: left; line-height: 1.6; font-family: monospace; }
    b { color: #fff; }
    .flex-row {
    display: flex;
    gap: 5px;
    margin-bottom: 10px;
}

.flex-row input {
    flex: 2;
}

.flex-row select {
    flex: 1;
    background: black;
    color: #bb86fc;
    border: 1px solid #7c3aed;
    border-radius: 5px;
    padding: 8px;
}

.list-box {
    max-height: 200px;
    overflow-y: auto;
    margin-top: 10px;
    border-top: 1px solid #333;
    padding-top: 10px;
}

.toggle-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    background: #1a1a2e;
    margin: 5px 0;
    padding: 5px 10px;
    border-radius: 4px;
    font-size: 0.9em;
}

.delete-btn {
    background: #d32f2f;
    color: white;
    border: none;
    padding: 3px 8px;
    font-size: 0.8em;
    border-radius: 3px;
    cursor: pointer;
}

.delete-btn:hover {
    background: #b71c1c;
}

.role-select {
    width: 100%;
    margin-bottom: 10px;

    background: #1a1a2e;        /* dark base */
    color: #eae6ff;             /* light text */
    border: 1px solid #6c5ce7;  /* purple accent */
    border-radius: 8px;

    padding: 10px 12px;
    font-size: 14px;

    outline: none;

    appearance: none;
    -webkit-appearance: none;
    -moz-appearance: none;

    cursor: pointer;
}

.role-select:hover {
    border-color: #a29bfe;
    box-shadow: 0 0 8px rgba(108, 92, 231, 0.4);
}

.role-select:focus {
    border-color: #a29bfe;
    box-shadow: 0 0 0 3px rgba(108, 92, 231, 0.25);
}

.role-select option {
    background: #1a1a2e;
    color: #eae6ff;
}

.card {
    background: #0f0f1a;
    color: #eae6ff;
    border: 1px solid rgba(108, 92, 231, 0.25);
    border-radius: 12px;
    padding: 16px;
}
</style>
</head>
<body>

<h1>Bell ringer VEZÉRLŐPANEL</h1>

<div class="container">
    <div class="card">
        <h3>Vezérlés</h3>
        <button onclick="send('/api/toggle')">BE / KI Kapcsolás</button>
        <button onclick="send('/api/pulse')">IMPULZUS MÓD</button>
        <hr style="border:0; border-top:1px solid #333;">
        <button onclick="send('/api/ring')">CSENGÉS (Rövid)</button>
        <button onclick="send('/api/ring-long')">CSENGÉS (Hosszú)</button>
        <hr style="border:0; border-top:1px solid #333;">
        <button onclick="send('/api/high')">MANUÁLIS HIGH</button>
        <button onclick="send('/api/low')">MANUÁLIS LOW</button>
    </div>

    <div class="card">
        <h3>Rendszerállapot</h3>
        <div id="status">Betöltés...</div>
    </div>

    <div class="card">
        <h3>Időzítések</h3>
        <div class="day-selector">
            <button class="day-btn" id="btn-Hétfő" onclick="setDay('Hétfő')">H</button>
            <button class="day-btn" id="btn-Kedd" onclick="setDay('Kedd')">K</button>
            <button class="day-btn" id="btn-Szerda" onclick="setDay('Szerda')">Sze</button>
            <button class="day-btn" id="btn-Csütörtök" onclick="setDay('Csütörtök')">Cs</button>
            <button class="day-btn" id="btn-Péntek" onclick="setDay('Péntek')">P</button>
            <button class="day-btn" id="btn-Szombat" onclick="setDay('Szombat')">Szo</button>
            <button class="day-btn" id="btn-Vasárnap" onclick="setDay('Vasárnap')">V</button>
        </div>
        <h4 id="currentDayDisplay">Nap: Hétfő</h4>
        <input id="timeInput" placeholder="ÓÓ:PP:MM">
        <button onclick="addTime()">Hozzáadás</button>
        <div id="timesList" style="max-height: 200px; overflow-y: auto;"></div>
    </div>

    <div class="card">
        <h3>Rövid időpontok</h3>
        <input id="shortInput" placeholder="ÓÓ:PP:MM">
        <button onclick="addShort()">Hozzáadás</button>
        <div id="shortTimesList" style="max-height: 150px; overflow-y: auto;"></div>
    </div>

    <div class="card">
        <h3>Egyedi hang időponthoz</h3>
        <p>Másold az MP3 fájlokat a program melletti sounds mappába</p>
        <input id="audioTime" placeholder="ÓÓ:PP:MM (pl. 07:55:00)">
        <select id="audioFileSelect"><option value="">Helyi MP3 kiválasztása...</option></select>
        <button onclick="assignScheduledAudio()">Hozzárendelés</button>
        <div id="audioList" class="list-box"></div>
    </div>

    <div class="card">
        <h3>Fájlkezelés</h3>
        <input id="fileInput" placeholder="uj_idorend"
       oninput="this.value = this.value.replace(/[^a-zA-Z0-9]/g, '')">
        <button onclick="createFile()">Új fájl létrehozása</button>
        <div id="filesList" style="max-height: 150px; overflow-y: auto; margin-top:10px;"></div>
    </div>
<div class="card">
    <h3>Időzített kapcsolás</h3>

    <div class="flex-row">
        <input id="toggleDT" placeholder="ÉÉHHNN ÓÓPPMM">
        <select id="toggleState">
            <option value="1">BE</option>
            <option value="0">KI</option>
        </select>
    </div>

    <button onclick="addToggle()">Ütemezés hozzáadása</button>

    <div id="toggleList" class="list-box"></div>
</div>

<div class="card">
    <h3>Felhasználók</h3>
	


    <input id="newUsername" placeholder="Felhasználónév">

    <select id="newRole" class="role-select">
    <option value="viewer">Viewer</option>
    <option value="operator">Operator</option>
    <option value="admin">Admin</option>
	</select>

    <input id="newPassword" type="password" placeholder="Jelszó">

    <button onclick="addUser()">Felhasználó hozzáadása</button>

    <div id="usersList" class="list-box"></div>
	
		<hr style="border:0; border-top:1px solid #333; margin:10px 0;">

	<h4 style="margin:5px 0;">Jelszó csere (saját user)</h4>

	<input id="oldPassword" type="password" placeholder="Régi jelszó">
	<input id="newPasswordChange" type="password" placeholder="Új jelszó">

	<button onclick="changePassword()">Jelszó módosítása</button>
	
</div>

</div>

<button class="panic-btn" onclick="send('/api/emergency-stop')">VÉSZ<br>STOP</button>

<script>
    let currentDay = "Hétfő";

    function send(url) {
        fetch(url).then(() => update());
    }

    function setDay(day) {
        currentDay = day;
        document.querySelectorAll('.day-btn').forEach(b => b.classList.remove('active-day'));
        document.getElementById('btn-' + day).classList.add('active-day');
        document.getElementById("currentDayDisplay").innerText = "Nap: " + day;
        loadTimes();
    }

    function renderStatus(data) {
        document.getElementById('status').innerHTML = 
            "<b>IDŐ:</b> " + data.time + "<br>" +
            "<b>ÁLLAPOT:</b> " + data.status + "<br>" +
            "<b>ÜZEM:</b> " + (data.enabled ? "<span style='color:#0f0'>AKTÍV</span>" : "<span style='color:#f00'>TILTVA</span>") + "<br>" +
            "<b>IMPULZUS:</b> " + (data.pulseMode ? "BE" : "KI") + "<br>" +
            "<b>FÁJL:</b> " + data.currentFile + "<br><hr>" +
            "<b>KÖVETKEZŐ:</b> " + data.nextEvent + "<br>" +
            "<b>VISSZASZÁMLÁLÁS:</b> <span style='font-size:1.2em; color:#bb86fc;'>" + data.countdown + "</span>";
    }

    async function update() {
        try {
            let res = await fetch('/api/status');
            let data = await res.json();
            renderStatus(data);
        } catch (e) { console.error("Status update error", e); }
    }


async function loadLocalAudioFiles() {
    const select = document.getElementById('audioFileSelect');
    if (!select) return;
    const previous = select.value;
    try {
        const res = await fetch('/api/local-audio-files');
        if (!res.ok) throw new Error(await res.text());
        const files = await res.json();
        select.innerHTML = '<option value="">Helyi MP3 kiválasztása...</option>';
        (files || []).forEach(name => {
            const option = document.createElement('option');
            option.value = name;
            option.textContent = name;
            select.appendChild(option);
        });
        if ((files || []).includes(previous)) select.value = previous;
    } catch (e) { console.error('Local MP3 list error:', e); }
}
async function loadAudioSchedules() {
    const res = await fetch('/api/audio-schedules');
    if (!res.ok) return;
    const data = await res.json();
    const list = document.getElementById('audioList');
    if (!list) return;
    list.innerHTML = '';
    Object.keys(data || {}).sort().forEach(t => {
        const row = document.createElement('div');
        row.className = 'time-item';
        const label = document.createElement('span');
        label.textContent = t + ' → ' + data[t];
        const del = document.createElement('button');
        del.className = 'small-btn';
        del.textContent = 'Törlés / Delete';
        del.onclick = async () => {
            await fetch('/api/delete-audio-schedule?t=' + encodeURIComponent(t));
            loadAudioSchedules();
    loadLocalAudioFiles();
        };
        row.appendChild(label); row.appendChild(del); list.appendChild(row);
    });
}
async function assignScheduledAudio() {
    const t = document.getElementById('audioTime').value.trim();
    const select = document.getElementById('audioFileSelect');
    const filename = select ? select.value : '';
    if (!/^([01]\d|2[0-3]):[0-5]\d:[0-5]\d$/.test(t) || !filename) {
        alert('Adj meg érvényes időpontot (HH:MM:SS) és válassz egy helyi MP3 fájlt!');
        return;
    }
    const assign = await fetch('/api/add-audio-schedule?t=' + encodeURIComponent(t) + '&file=' + encodeURIComponent(filename));
    if (!assign.ok) { alert(await assign.text()); return; }
    document.getElementById('audioTime').value = '';
    select.value = '';
    loadAudioSchedules();
    loadLocalAudioFiles();
}

async function loadTimes() {
        let res = await fetch('/api/times');
        let data = await res.json();
        let list = data[currentDay] || [];
        let html = "";
        list.sort().forEach(t => {
            html += '<div class="time-item"><span>' + t + '</span><button class="small-btn" onclick="deleteTime(\'' + t + '\')">Törlés</button></div>';
        });
        document.getElementById('timesList').innerHTML = html;
    }

    async function addTime() {
        let t = document.getElementById('timeInput').value;
        if(!t) return;
        await fetch('/api/add-time?day=' + currentDay + '&t=' + t);
        document.getElementById('timeInput').value = "";
        loadTimes();
    }

    async function deleteTime(t) {
        if(confirm('Törli ezt az időpontot: ' + t + '?')) {
            await fetch('/api/delete-time?day=' + currentDay + '&t=' + t);
            loadTimes();
        }
    }

    async function loadShortTimes() {
        let res = await fetch('/api/short-times');
        let data = await res.json();
        let html = "";
        data.sort().forEach(t => {
            html += '<div class="time-item"><span>' + t + '</span><button class="small-btn" onclick="deleteShort(\'' + t + '\')">X</button></div>';
        });
        document.getElementById('shortTimesList').innerHTML = html;
    }

    async function addShort() {
        let t = document.getElementById('shortInput').value;
        await fetch('/api/add-short-time?t=' + t);
        document.getElementById('shortInput').value = "";
        loadShortTimes();
    }

    async function deleteShort(t) {
        await fetch('/api/delete-short-time?t=' + t);
        loadShortTimes();
    }

    async function loadFiles() {
        let res = await fetch('/api/files');
        let data = await res.json();
        let html = "";
        data.forEach(f => {
            html += '<div class="time-item"><span style="font-size:0.9em">' + f + '</span><button class="small-btn" onclick="loadFile(\'' + f + '\')">Betölt</button></div>';
        });
        document.getElementById('filesList').innerHTML = html;
    }

    async function loadFile(name) {
        await fetch('/api/load-file?name=' + name);
        update();
        loadTimes();
    }

async function createFile() {
    let input = document.getElementById('fileInput');
    let name = input.value;

    if (!name) return;

    
    name = name.replace(/[^a-zA-Z0-9]/g, '');

    if (!name) {
        alert("Csak betűk és számok engedélyezettek!");
        return;
    }

    
    if (!name.endsWith('.txt')) {
        name += '.txt';
    }

    await fetch('/api/new-file?name=' + encodeURIComponent(name));

    input.value = "";
    loadFiles();
}

function refreshToggles() {
    fetch('/api/toggles')
        .then(response => response.json())
        .then(data => {
            const listDiv = document.getElementById('toggleList');
            listDiv.innerHTML = '';

            if (!data || data.length === 0) {
                listDiv.innerHTML = '<p style="font-size: 0.8em; color: #888;">Nincs aktív ütemezés.</p>';
                return;
            }

            data.forEach((item, index) => {
                const d = new Date(item.Time);
                const pad = n => String(n).padStart(2, '0');
                const dateStr =
                    pad(d.getFullYear() % 100) + "." +
                    pad(d.getMonth() + 1) + "." +
                    pad(d.getDate()) + " " +
                    pad(d.getUTCHours()) + ":" +
                    pad(d.getUTCMinutes()) + ":" +
                    pad(d.getUTCSeconds());
                const stateText = item.State ? '<span style="color: #4caf50;">BE</span>' : '<span style="color: #f44336;">KI</span>';

                const div = document.createElement('div');
                div.className = "toggle-item";
                
                div.innerHTML = '<span>' + dateStr + ' ➔ <b>' + stateText + '</b></span>' +
                                '<button class="delete-btn" onclick="deleteToggle(' + index + ')">Törlés</button>'
                
                listDiv.appendChild(div);
            });
        });
}

function addToggle() {
    const dt = document.getElementById('toggleDT').value.trim();
    const state = document.getElementById('toggleState').value;

    if (!dt) {
        alert("Adj meg egy dátumot! (ÉÉHHNN ÓÓPPMM)");
        return;
    }

    fetch('/api/add-toggle?dt=' + encodeURIComponent(dt) + '&state=' + state)
        .then(response => response.text())
        .then(res => {
            if (res === "ok") {
                document.getElementById('toggleDT').value = '';
                refreshToggles();
            } else {
                alert("Hiba: " + res);
            }
        });
}

function deleteToggle(index) {
    if (!confirm("Biztosan törlöd ezt az ütemezést?")) return;

    fetch('/api/delete-toggle?index=' + index)
        .then(response => response.text())
        .then(res => {
            if (res === "ok") {
                refreshToggles();
            } else {
                alert("Hiba a törlés során: " + res);
            }
        });
}


    
function initWS() {
    let protocol = window.location.protocol === "https:" ? "wss://" : "ws://";
    let ws = new WebSocket(protocol + window.location.host + "/ws");

    ws.onmessage = (event) => renderStatus(JSON.parse(event.data));
    ws.onclose = () => setTimeout(initWS, 3000);
}
    async function loadUsers() {
    try {
        const res = await fetch('/api/users');
        const data = await res.json();

        let html = "";

        for (let i = 0; i < data.length; i++) {
            const u = data[i];

            html +=
                "<div class='time-item'>" +
                    "<span>" + u.username + " (" + u.role + ")</span>" +
                    "<button class='small-btn' onclick=\"deleteUser('" + u.username + "')\">X</button>" +
                "</div>";
        }

        document.getElementById('usersList').innerHTML = html;

    } catch (err) {
        console.error("loadUsers failed:", err);
        document.getElementById('usersList').innerHTML =
            "<div style='color:red'>Failed to load users</div>";
    }
}

async function addUser() {
    const username = document.getElementById('newUsername').value.trim();
    const password = document.getElementById('newPassword').value.trim();
    const role = document.getElementById('newRole').value;

    if (!username || !password) {
        alert("Adj meg felhasználónevet és jelszót!");
        return;
    }

    let res = await fetch(
        '/api/add-user?' +
        'username=' + encodeURIComponent(username) +
        '&password=' + encodeURIComponent(password) +
        '&role=' + encodeURIComponent(role)
    );

    let txt = await res.text();

    if (txt !== "ok") {
        alert(txt);
        return;
    }

    document.getElementById('newUsername').value = "";
    document.getElementById('newPassword').value = "";

    loadUsers();
}

async function deleteUser(username) {
    if (!confirm("Törlöd ezt a felhasználót?")) return;

    let res = await fetch(
        '/api/delete-user?username=' +
        encodeURIComponent(username)
    );

    let txt = await res.text();

    if (txt !== "ok") {
        alert(txt);
        return;
    }

    loadUsers();
}

async function changePassword() {
    const oldPass = document.getElementById('oldPassword').value.trim();
    const newPass = document.getElementById('newPasswordChange').value.trim();

    if (!oldPass || !newPass) {
        alert("Add meg a régi és új jelszót!");
        return;
    }

    let res = await fetch(
        '/api/change-password?' +
        'old=' + encodeURIComponent(oldPass) +
        '&new=' + encodeURIComponent(newPass)
    );

    let txt = await res.text();

    if (txt !== "ok") {
        alert("Hiba: " + txt);
        return;
    }

    document.getElementById('oldPassword').value = "";
    document.getElementById('newPasswordChange').value = "";

    alert("Jelszó sikeresen módosítva");
}

    
    setDay('Hétfő');
    loadFiles();
    loadShortTimes();
    loadAudioSchedules();
    loadLocalAudioFiles();
    initWS();
    refreshToggles();
    loadUsers();
    
</script>
</body>
</html>
`

const htmlPageEng = `
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<title>Bell ringer CONTROL PANEL</title>
<style>
    body { background: #0a0a0f; color: #d0b3ff; font-family: Arial, sans-serif; text-align: center; margin: 0; padding-bottom: 80px; }
    h1 { color: #bb86fc; padding: 20px; }
    .container { display: flex; flex-wrap: wrap; justify-content: center; gap: 15px; padding: 10px; }
    .card { background: #12121a; border: 1px solid #7c3aed; border-radius: 10px; padding: 20px; width: 320px; box-shadow: 0 0 15px #7c3aed44; }
    h3 { border-bottom: 1px solid #7c3aed; padding-bottom: 10px; margin-top: 0; }
    button { background: #1a1a2e; color: #bb86fc; border: 1px solid #7c3aed; padding: 10px; margin: 5px 0; cursor: pointer; width: 100%; border-radius: 5px; transition: 0.2s; }
    button:hover { background: #7c3aed; color: white; }
    input { background: black; color: #bb86fc; border: 1px solid #7c3aed; padding: 8px; width: calc(100% - 20px); margin-bottom: 10px; border-radius: 5px; }
    .panic-btn { position: fixed; bottom: 20px; right: 20px; width: 60px; height: 60px; background: red; color: white; border: none; border-radius: 50%; font-size: 14px; font-weight: bold; cursor: pointer; box-shadow: 0 0 15px red; z-index: 9999; transition: 0.3s; }
    .time-item { display: flex; justify-content: space-between; align-items: center; background: #1a1a2e; margin: 5px 0; padding: 5px 10px; border-radius: 4px; }
    .small-btn { width: auto; padding: 5px 10px; font-size: 12px; margin: 0; background: #321d52; }
    .day-selector { display: flex; flex-wrap: wrap; justify-content: center; gap: 5px; margin-bottom: 10px; }
    .day-btn { width: 40px; padding: 8px 0; font-size: 12px; }
    .active-day { background: #7c3aed; color: white; }
    #status { text-align: left; line-height: 1.6; font-family: monospace; }
    b { color: #fff; }
    .flex-row {
    display: flex;
    gap: 5px;
    margin-bottom: 10px;
}

.flex-row input {
    flex: 2;
}

.flex-row select {
    flex: 1;
    background: black;
    color: #bb86fc;
    border: 1px solid #7c3aed;
    border-radius: 5px;
    padding: 8px;
}

.list-box {
    max-height: 200px;
    overflow-y: auto;
    margin-top: 10px;
    border-top: 1px solid #333;
    padding-top: 10px;
}

.toggle-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    background: #1a1a2e;
    margin: 5px 0;
    padding: 5px 10px;
    border-radius: 4px;
    font-size: 0.9em;
}

.delete-btn {
    background: #d32f2f;
    color: white;
    border: none;
    padding: 3px 8px;
    font-size: 0.8em;
    border-radius: 3px;
    cursor: pointer;
}

.delete-btn:hover {
    background: #b71c1c;
}

.role-select {
    width: 100%;
    margin-bottom: 10px;

    background: #1a1a2e;
    color: #eae6ff;
    border: 1px solid #6c5ce7;
    border-radius: 8px;

    padding: 10px 12px;
    font-size: 14px;

    outline: none;

    appearance: none;
    -webkit-appearance: none;
    -moz-appearance: none;

    cursor: pointer;
}

.role-select:hover {
    border-color: #a29bfe;
    box-shadow: 0 0 8px rgba(108, 92, 231, 0.4);
}

.role-select:focus {
    border-color: #a29bfe;
    box-shadow: 0 0 0 3px rgba(108, 92, 231, 0.25);
}

.role-select option {
    background: #1a1a2e;
    color: #eae6ff;
}

.card {
    background: #0f0f1a;
    color: #eae6ff;
    border: 1px solid rgba(108, 92, 231, 0.25);
    border-radius: 12px;
    padding: 16px;
}

.panic-btn {
    position: fixed;
    bottom: 20px;
    right: 20px;
    width: 70px;
    height: 70px;

    background: red;
    color: white;
    border: none;
    border-radius: 50%;
    font-size: 10px;
    font-weight: bold;

    cursor: pointer;
    box-shadow: 0 0 15px red;
    z-index: 9999;
    transition: 0.3s;

    display: flex;
    align-items: center;
    justify-content: center;
    text-align: center;
    line-height: 1.1;
}
</style>
</head>
<body>

<h1>Bell ringer CONTROL PANEL</h1>

<div class="container">
    <div class="card">
        <h3>Control</h3>
        <button onclick="send('/api/toggle')">ON / OFF Toggle</button>
        <button onclick="send('/api/pulse')">PULSE MODE</button>
        <hr style="border:0; border-top:1px solid #333;">
        <button onclick="send('/api/ring')">RING (Short)</button>
        <button onclick="send('/api/ring-long')">RING (Long)</button>
        <hr style="border:0; border-top:1px solid #333;">
        <button onclick="send('/api/high')">MANUAL HIGH</button>
        <button onclick="send('/api/low')">MANUAL LOW</button>
    </div>

    <div class="card">
        <h3>System Status</h3>
        <div id="status">Loading...</div>
    </div>

    <div class="card">
        <h3>Scheduling</h3>
        <div class="day-selector">
            <button class="day-btn" id="btn-Hétfő" onclick="setDay('Hétfő')">H</button>
            <button class="day-btn" id="btn-Kedd" onclick="setDay('Kedd')">K</button>
            <button class="day-btn" id="btn-Szerda" onclick="setDay('Szerda')">Sze</button>
            <button class="day-btn" id="btn-Csütörtök" onclick="setDay('Csütörtök')">Cs</button>
            <button class="day-btn" id="btn-Péntek" onclick="setDay('Péntek')">P</button>
            <button class="day-btn" id="btn-Szombat" onclick="setDay('Szombat')">Szo</button>
            <button class="day-btn" id="btn-Vasárnap" onclick="setDay('Vasárnap')">V</button>
        </div>
        <h4 id="currentDayDisplay">Day: Monday</h4>
        <input id="timeInput" placeholder="HH:MM:SS">
        <button onclick="addTime()">Add</button>
        <div id="timesList" style="max-height: 200px; overflow-y: auto;"></div>
    </div>

    <div class="card">
        <h3>Short times</h3>
        <input id="shortInput" placeholder="HH:MM:SS">
        <button onclick="addShort()">Add</button>
        <div id="shortTimesList" style="max-height: 150px; overflow-y: auto;"></div>
    </div>

    <div class="card">
        <h3>Custom sound by time</h3>
        <p>Copy MP3 files to the sounds folder to select them here</p>
        <input id="audioTime" placeholder="HH:MM:SS (e.g. 07:55:00)">
        <select id="audioFileSelect"><option value="">Select a local MP3...</option></select>
         <button onclick="assignScheduledAudio()">Assign sound</button>
        <div id="audioList" class="list-box"></div>
    </div>

    <div class="card">
        <h3>File management</h3>
        <input id="fileInput" placeholder="new_schedule"
       oninput="this.value = this.value.replace(/[^a-zA-Z0-9]/g, '')">
        <button onclick="createFile()">Create new file</button>
        <div id="filesList" style="max-height: 150px; overflow-y: auto; margin-top:10px;"></div>
    </div>
<div class="card">
    <h3>Scheduled switching</h3>

    <div class="flex-row">
        <input id="toggleDT" placeholder="YYMMDD HHMMSS">
        <select id="toggleState">
            <option value="1">ON</option>
            <option value="0">OFF</option>
        </select>
    </div>

    <button onclick="addToggle()">Add schedule</button>

    <div id="toggleList" class="list-box"></div>
</div>

<div class="card">
    <h3>Users</h3>

    <input id="newUsername" placeholder="Username">

    <select id="newRole" class="role-select">
    <option value="viewer">Viewer</option>
    <option value="operator">Operator</option>
    <option value="admin">Admin</option>
</select>

    <input id="newPassword" type="password" placeholder="Password">

    <button onclick="addUser()">Add user</button>

    <div id="usersList" class="list-box"></div>
	
	<h4 style="margin:5px 0;">Password change (own user)</h4>

	<input id="oldPassword" type="password" placeholder="old password">
	<input id="newPasswordChange" type="password" placeholder="new password">

	<button onclick="changePassword()">Change password</button>
</div>

</div>

<button class="panic-btn" onclick="send('/api/emergency-stop')">EMERGENCY<br>STOP</button>

<script>
    let currentDay = "Hétfő";

    function send(url) {
        fetch(url).then(() => update());
    }

    function setDay(day) {
        currentDay = day;
        document.querySelectorAll('.day-btn').forEach(b => b.classList.remove('active-day'));
        document.getElementById('btn-' + day).classList.add('active-day');
        document.getElementById("currentDayDisplay").innerText = "Day: " + day;
        loadTimes();
    }

    function renderStatus(data) {
        document.getElementById('status').innerHTML = 
            "<b>TIME:</b> " + data.time + "<br>" +
            "<b>STATUS:</b> " + data.status + "<br>" +
            "<b>MODE:</b> " + (data.enabled ? "<span style='color:#0f0'>ACTIVE</span>" : "<span style='color:#f00'>DISABLED</span>") + "<br>" +
            "<b>PULSE:</b> " + (data.pulseMode ? "ON" : "OFF") + "<br>" +
            "<b>FILE:</b> " + data.currentFile + "<br><hr>" +
            "<b>NEXT:</b> " + data.nextEvent + "<br>" +
            "<b>COUNTDOWN:</b> <span style='font-size:1.2em; color:#bb86fc;'>" + data.countdown + "</span>";
    }

    async function update() {
        try {
            let res = await fetch('/api/status');
            let data = await res.json();
            renderStatus(data);
        } catch (e) { console.error("Status update error", e); }
    }


async function loadLocalAudioFiles() {
    const select = document.getElementById('audioFileSelect');
    if (!select) return;
    const previous = select.value;
    try {
        const res = await fetch('/api/local-audio-files');
        if (!res.ok) throw new Error(await res.text());
        const files = await res.json();
        select.innerHTML = '<option value="">Helyi MP3 kiválasztása...</option>';
        (files || []).forEach(name => {
            const option = document.createElement('option');
            option.value = name;
            option.textContent = name;
            select.appendChild(option);
        });
        if ((files || []).includes(previous)) select.value = previous;
    } catch (e) { console.error('Local MP3 list error:', e); }
}
async function loadAudioSchedules() {
    const res = await fetch('/api/audio-schedules');
    if (!res.ok) return;
    const data = await res.json();
    const list = document.getElementById('audioList');
    if (!list) return;
    list.innerHTML = '';
    Object.keys(data || {}).sort().forEach(t => {
        const row = document.createElement('div');
        row.className = 'time-item';
        const label = document.createElement('span');
        label.textContent = t + ' → ' + data[t];
        const del = document.createElement('button');
        del.className = 'small-btn';
        del.textContent = 'Törlés / Delete';
        del.onclick = async () => {
            await fetch('/api/delete-audio-schedule?t=' + encodeURIComponent(t));
            loadAudioSchedules();
    loadLocalAudioFiles();
        };
        row.appendChild(label); row.appendChild(del); list.appendChild(row);
    });
}
async function assignScheduledAudio() {
    const t = document.getElementById('audioTime').value.trim();
    const select = document.getElementById('audioFileSelect');
    const filename = select ? select.value : '';
    if (!/^([01]\d|2[0-3]):[0-5]\d:[0-5]\d$/.test(t) || !filename) {
        alert('Adj meg érvényes időpontot (HH:MM:SS) és válassz egy helyi MP3 fájlt!');
        return;
    }
    const assign = await fetch('/api/add-audio-schedule?t=' + encodeURIComponent(t) + '&file=' + encodeURIComponent(filename));
    if (!assign.ok) { alert(await assign.text()); return; }
    document.getElementById('audioTime').value = '';
    select.value = '';
    loadAudioSchedules();
    loadLocalAudioFiles();
}

async function loadTimes() {
        let res = await fetch('/api/times');
        let data = await res.json();
        let list = data[currentDay] || [];
        let html = "";
        list.sort().forEach(t => {
            html += '<div class="time-item"><span>' + t + '</span><button class="small-btn" onclick="deleteTime(\'' + t + '\')">Delete</button></div>';
        });
        document.getElementById('timesList').innerHTML = html;
    }

    async function addTime() {
        let t = document.getElementById('timeInput').value;
        if(!t) return;
        await fetch('/api/add-time?day=' + currentDay + '&t=' + t);
        document.getElementById('timeInput').value = "";
        loadTimes();
    }

    async function deleteTime(t) {
        if(confirm('Delete this time: ' + t + '?')) {
            await fetch('/api/delete-time?day=' + currentDay + '&t=' + t);
            loadTimes();
        }
    }

    async function loadShortTimes() {
        let res = await fetch('/api/short-times');
        let data = await res.json();
        let html = "";
        data.sort().forEach(t => {
            html += '<div class="time-item"><span>' + t + '</span><button class="small-btn" onclick="deleteShort(\'' + t + '\')">X</button></div>';
        });
        document.getElementById('shortTimesList').innerHTML = html;
    }

    async function addShort() {
        let t = document.getElementById('shortInput').value;
        await fetch('/api/add-short-time?t=' + t);
        document.getElementById('shortInput').value = "";
        loadShortTimes();
    }

    async function deleteShort(t) {
        await fetch('/api/delete-short-time?t=' + t);
        loadShortTimes();
    }

    async function loadFiles() {
        let res = await fetch('/api/files');
        let data = await res.json();
        let html = "";
        data.forEach(f => {
            html += '<div class="time-item"><span style="font-size:0.9em">' + f + '</span><button class="small-btn" onclick="loadFile(\'' + f + '\')">Load</button></div>';
        });
        document.getElementById('filesList').innerHTML = html;
    }

    async function loadFile(name) {
        await fetch('/api/load-file?name=' + name);
        update();
        loadTimes();
    }

async function createFile() {
    let input = document.getElementById('fileInput');
    let name = input.value;

    if (!name) return;

    
    name = name.replace(/[^a-zA-Z0-9]/g, '');

    if (!name) {
        alert("Only letters and numbers allowed!");
        return;
    }

    
    if (!name.endsWith('.txt')) {
        name += '.txt';
    }

    await fetch('/api/new-file?name=' + encodeURIComponent(name));

    input.value = "";
    loadFiles();
}

function refreshToggles() {
    fetch('/api/toggles')
        .then(response => response.json())
        .then(data => {
            const listDiv = document.getElementById('toggleList');
            listDiv.innerHTML = '';

            if (!data || data.length === 0) {
                listDiv.innerHTML = '<p style="font-size: 0.8em; color: #888;">No active schedule.</p>';
                return;
            }

            data.forEach((item, index) => {
                const d = new Date(item.Time);
                const pad = n => String(n).padStart(2, '0');
                const dateStr =
                    pad(d.getFullYear() % 100) + "." +
                    pad(d.getMonth() + 1) + "." +
                    pad(d.getDate()) + " " +
                    pad(d.getUTCHours()) + ":" +
                    pad(d.getUTCMinutes()) + ":" +
                    pad(d.getUTCSeconds());
                const stateText = item.State ? '<span style="color: #4caf50;">ON</span>' : '<span style="color: #f44336;">OFF</span>';

                const div = document.createElement('div');
                div.className = "toggle-item";
                
                div.innerHTML = '<span>' + dateStr + ' ➔ <b>' + stateText + '</b></span>' +
                                '<button class="delete-btn" onclick="deleteToggle(' + index + ')">Delete</button>'
                
                listDiv.appendChild(div);
            });
        });
}

function addToggle() {
    const dt = document.getElementById('toggleDT').value.trim();
    const state = document.getElementById('toggleState').value;

    if (!dt) {
        alert("Enter a date! (YYMMDD HHMMSS)");
        return;
    }

    fetch('/api/add-toggle?dt=' + encodeURIComponent(dt) + '&state=' + state)
        .then(response => response.text())
        .then(res => {
            if (res === "ok") {
                document.getElementById('toggleDT').value = '';
                refreshToggles();
            } else {
                alert("Error: " + res);
            }
        });
}

function deleteToggle(index) {
    if (!confirm("Are you sure you want to delete this schedule?")) return;

    fetch('/api/delete-toggle?index=' + index)
        .then(response => response.text())
        .then(res => {
            if (res === "ok") {
                refreshToggles();
            } else {
                alert("Error deleting schedule: " + res);
            }
        });
}


    
function initWS() {
    let protocol = window.location.protocol === "https:" ? "wss://" : "ws://";
    let ws = new WebSocket(protocol + window.location.host + "/ws");

    ws.onmessage = (event) => renderStatus(JSON.parse(event.data));
    ws.onclose = () => setTimeout(initWS, 3000);
}
    async function loadUsers() {
    try {
        const res = await fetch('/api/users');
        const data = await res.json();

        let html = "";

        for (let i = 0; i < data.length; i++) {
            const u = data[i];

            html +=
                "<div class='time-item'>" +
                    "<span>" + u.username + " (" + u.role + ")</span>" +
                    "<button class='small-btn' onclick=\"deleteUser('" + u.username + "')\">X</button>" +
                "</div>";
        }

        document.getElementById('usersList').innerHTML = html;

    } catch (err) {
        console.error("loadUsers failed:", err);
        document.getElementById('usersList').innerHTML =
            "<div style='color:red'>Failed to load users</div>";
    }
}

async function addUser() {
    const username = document.getElementById('newUsername').value.trim();
    const password = document.getElementById('newPassword').value.trim();
    const role = document.getElementById('newRole').value;

    if (!username || !password) {
        alert("Enter username and password!");
        return;
    }

    let res = await fetch(
        '/api/add-user?' +
        'username=' + encodeURIComponent(username) +
        '&password=' + encodeURIComponent(password) +
        '&role=' + encodeURIComponent(role)
    );

    let txt = await res.text();

    if (txt !== "ok") {
        alert(txt);
        return;
    }

    document.getElementById('newUsername').value = "";
    document.getElementById('newPassword').value = "";

    loadUsers();
}

async function deleteUser(username) {
    if (!confirm("Delete this user?")) return;

    let res = await fetch(
        '/api/delete-user?username=' +
        encodeURIComponent(username)
    );

    let txt = await res.text();

    if (txt !== "ok") {
        alert(txt);
        return;
    }

    loadUsers();
}

async function changePassword() {
    const oldPass = document.getElementById('oldPassword').value.trim();
    const newPass = document.getElementById('newPasswordChange').value.trim();

    if (!oldPass || !newPass) {
        alert("Add meg a régi és új jelszót!");
        return;
    }

    let res = await fetch(
        '/api/change-password?' +
        'old=' + encodeURIComponent(oldPass) +
        '&new=' + encodeURIComponent(newPass)
    );

    let txt = await res.text();

    if (txt !== "ok") {
        alert("Hiba: " + txt);
        return;
    }

    document.getElementById('oldPassword').value = "";
    document.getElementById('newPasswordChange').value = "";

    alert("Jelszó sikeresen módosítva");
}

    
    setDay('Hétfő');
    loadFiles();
    loadShortTimes();
    loadAudioSchedules();
    loadLocalAudioFiles();
    initWS();
    refreshToggles();
    loadUsers();
    
</script>
</body>
</html>
`

const html2 = `
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<title>Következő csengés</title>

<style>
body {
    margin:0;
    height:100vh;
    display:flex;
    justify-content:center;
    align-items:center;
    font-family:Arial;
    color:white;
    overflow:hidden;
    background: linear-gradient(270deg,#6a00ff,#0011ff);
    background-size:400% 400%;
    animation: bg 10s ease infinite;
}

@keyframes bg {
    0%{background-position:0% 50%}
    50%{background-position:100% 50%}
    100%{background-position:0% 50%}
}

#t {
    font-size:150px;
    font-weight:900;
    text-shadow:0 0 30px rgba(255,255,255,0.6);
    transition: transform 0.15s ease;
}
</style>
</head>

<body>

<div id="t">--:--:--</div>

<script>
const el = document.getElementById("t");

let socket;

function connect() {

    const protocol = window.location.protocol === "https:" ? "wss://" : "ws://";
    socket = new WebSocket(protocol + window.location.host + "/nextring-ws");

    socket.onclose = () => {
        setTimeout(connect, 2000);
    };

    socket.onmessage = (event) => {
        try {
            const data = JSON.parse(event.data);

            if (data.countdown !== undefined) {
                el.textContent = data.countdown;

                el.style.transform = "scale(1.05)";
                setTimeout(() => el.style.transform = "scale(1)", 120);
            }
        } catch (_) {}
    };
}

connect();
</script>

</body>
</html>
`

const html3 = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">

<title>403 Unauthorized</title>

<style>
  :root {
    --bg: #2E1A47;
    --panel: #000000;
    --text: #f2e9ff;
    --accent: #b86bff;
    --danger: #ff0000;
  }

  body {
    margin: 0;
    height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    background: radial-gradient(circle at top, #2E1A47, var(--bg));
    color: var(--text);
    font-family: system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif;
  }

  .card {
    text-align: center;
    padding: 40px 50px;
    background: var(--panel);
    border: 1px solid var(--accent);
    border-radius: 16px;
    box-shadow: 0 0 40px rgba(184, 107, 255, 0.25);
  }

  h1 {
    font-size: 64px;
    margin: 0;
    color: var(--danger);
  }

  p {
    margin: 10px 0 0;
    font-size: 18px;
    color: var(--accent);
    letter-spacing: 1px;
  }
</style>
</head>

<body>
  <div class="card">
    <h1>403 Unauthorized</h1>
    <p>BellRinger IWS</p>
  </div>
</body>
</html>`

func hasPermission(userRole Role, required Role) bool {
	order := map[Role]int{
		RoleViewer:   1,
		RoleOperator: 2,
		RoleAdmin:    3,
	}

	return order[userRole] >= order[required]
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Basic realm="BellRinger"`)
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}

func auth(next func(http.ResponseWriter, *http.Request, WebUser)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		user, pass, ok := r.BasicAuth()
		if !ok {
			deny(w, r)
			return
		}

		webUsersMu.RLock()
		defer webUsersMu.RUnlock()

		for _, u := range webUsers {
			if u.Username == user {
				err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(pass))
				if err == nil {
					next(w, r, u)
					return
				}
			}
		}

		deny(w, r)
	}
}

func requireRole(u WebUser, roles ...Role) bool {
	for _, r := range roles {
		if u.Role == r {
			return true
		}
	}
	return false
}

func deny(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", `Basic realm="Bell Ringer Integrated Webserver"`)
	w.WriteHeader(http.StatusUnauthorized)
	fmt.Fprint(w, html3)
}

func stopWebServer() {
	if webServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		if err := webServer.Shutdown(ctx); err != nil {
			addLog("Web szerver leállítás hiba: " + err.Error())
		} else {
			addLog("Web szerver sikeresen leállt")
			webOn = false
			webServer = nil
		}
	}
}

func startWebServer() {
	if webPort == "" {
		webPort = "8074"
	}

	mux := http.NewServeMux()

	auth := func(next func(http.ResponseWriter, *http.Request, WebUser)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {

			user, pass, ok := r.BasicAuth()
			if !ok {
				deny(w, r)
				return
			}

			webUsersMu.RLock()
			defer webUsersMu.RUnlock()

			for _, u := range webUsers {
				if u.Username == user {
					err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(pass))
					if err == nil {
						next(w, r, u)
						return
					}
				}
			}

			deny(w, r)
		}
	}

	require := func(min Role, next func(http.ResponseWriter, *http.Request, WebUser)) func(http.ResponseWriter, *http.Request, WebUser) {
		return func(w http.ResponseWriter, r *http.Request, u WebUser) {
			if !hasPermission(u.Role, min) {
				unauthorized(w)
				return
			}
			next(w, r, u)
		}
	}

	mux.HandleFunc("/", auth(func(w http.ResponseWriter, r *http.Request, u WebUser) {
		w.Header().Set("Content-Type", "text/html; charset=UTF-8")
		fmt.Fprint(w, tr(htmlPageEng, htmlPage))
	}))

	mux.HandleFunc("/nextring-ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			_, nextTime, found := getNextEvent()

			countdown := "--:--:--"
			if found {
				diff := time.Until(nextTime)
				if diff > 0 {
					h := int(diff.Hours())
					m := int(diff.Minutes()) % 60
					s := int(diff.Seconds()) % 60
					countdown = fmt.Sprintf("%02d:%02d:%02d", h, m, s)
				} else {
					countdown = "00:00:00"
				}
			}

			msg := map[string]string{"countdown": countdown}

			if err := conn.WriteJSON(msg); err != nil {
				break
			}
		}
	})

	mux.HandleFunc("/nextring", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=UTF-8")
		fmt.Fprint(w, html2)
	})

	mux.HandleFunc("/api/status", auth(func(w http.ResponseWriter, r *http.Request, u WebUser) {

		eventStr, nextTime, ok := getNextEvent()

		countdown := "SOHA"
		if ok {
			diff := time.Until(nextTime)
			if diff < 0 {
				diff = 0
			}
			countdown = fmt.Sprintf("%02d:%02d:%02d",
				int(diff.Hours()),
				int(diff.Minutes())%60,
				int(diff.Seconds())%60,
			)
		}

		if !enabled {
			eventStr = "SOHA (tiltva)"
			countdown = "SOHA"
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"enabled":     enabled,
			"pulseMode":   pulseMode,
			"status":      statusText,
			"time":        time.Now().Format("15:04:05"),
			"currentFile": currentTimeFile,
			"schedules":   schedules,
			"nextEvent":   eventStr,
			"countdown":   countdown,
			"hasEvent":    ok,
			"user":        u.Username,
			"role":        u.Role,
		})
	}))

	mux.HandleFunc("/api/ring", auth(require(RoleOperator, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		addLog(fmt.Sprintf("WEB: api-ring - %s", u.Username))
		go triggerPulseOnceal()
		w.Write([]byte("ok"))
	})))

	mux.HandleFunc("/api/ring-long", auth(require(RoleOperator, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		addLog(fmt.Sprintf("WEB: api-ring-long - %s", u.Username))
		go triggerPulseOnce()
		w.Write([]byte("ok"))
	})))
	mux.HandleFunc("/api/high", auth(require(RoleAdmin, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		go SetHigh()
		addLog(fmt.Sprintf("WEB: api-high - %s", u.Username))
		w.Write([]byte("ok"))
	})))

	mux.HandleFunc("/api/low", auth(require(RoleOperator, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		go SetLow()
		addLog(fmt.Sprintf("WEB: api-low - %s", u.Username))
		w.Write([]byte("ok"))
	})))

	mux.HandleFunc("/api/toggle", auth(require(RoleAdmin, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		enabled = !enabled
		addLog(fmt.Sprintf("WEB: enabled=%v by %s", enabled, u.Username))
		w.Write([]byte("ok"))
	})))

	mux.HandleFunc("/api/pulse", auth(require(RoleOperator, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		pulseMode = !pulseMode
		if pulseMode {
			startPulse()
		}
		addLog(fmt.Sprintf("WEB: api-pulse - %s", u.Username))
		w.Write([]byte("ok"))
	})))

	mux.HandleFunc("/api/emergency-stop", auth(require(RoleAdmin, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		go emergencyStop()
		addLog(fmt.Sprintf("WEB: api-estop - %s", u.Username))
		w.Write([]byte("ok"))
	})))

	mux.HandleFunc("/api/times", auth(func(w http.ResponseWriter, r *http.Request, u WebUser) {
		json.NewEncoder(w).Encode(map[string][]string{
			"Hétfő":     schedules[time.Monday],
			"Kedd":      schedules[time.Tuesday],
			"Szerda":    schedules[time.Wednesday],
			"Csütörtök": schedules[time.Thursday],
			"Péntek":    schedules[time.Friday],
			"Szombat":   schedules[time.Saturday],
			"Vasárnap":  schedules[time.Sunday],
		})
	}))

	mux.HandleFunc("/api/add-time", auth(require(RoleOperator, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		dayStr := r.URL.Query().Get("day")
		t := strings.TrimSpace(r.URL.Query().Get("t"))

		parsed, err := time.Parse("15:04:05", t)
		if err != nil {
			http.Error(w, "invalid time format", 400)
			return
		}
		timeStr := parsed.Format("15:04:05")

		var day time.Weekday
		switch dayStr {
		case "Hétfő":
			day = time.Monday
		case "Kedd":
			day = time.Tuesday
		case "Szerda":
			day = time.Wednesday
		case "Csütörtök":
			day = time.Thursday
		case "Péntek":
			day = time.Friday
		case "Szombat":
			day = time.Saturday
		case "Vasárnap":
			day = time.Sunday
		default:
			http.Error(w, "invalid day", 400)
			return
		}

		schedulesMu.Lock()
		schedules[day] = append(schedules[day], timeStr)
		schedulesMu.Unlock()

		saveTimesToFile()
		addLog(fmt.Sprintf("WEB: api-timeadd - %s", u.Username))

		w.Write([]byte("ok"))
	})))
	mux.HandleFunc("/api/delete-time", auth(require(RoleOperator, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		dayStr := r.URL.Query().Get("day")
		t := r.URL.Query().Get("t")

		var day time.Weekday
		switch dayStr {
		case "Hétfő":
			day = time.Monday
		case "Kedd":
			day = time.Tuesday
		case "Szerda":
			day = time.Wednesday
		case "Csütörtök":
			day = time.Thursday
		case "Péntek":
			day = time.Friday
		case "Szombat":
			day = time.Saturday
		case "Vasárnap":
			day = time.Sunday
		default:
			http.Error(w, "invalid day", 400)
			return
		}

		schedulesMu.Lock()
		var newList []string
		for _, v := range schedules[day] {
			if v != t {
				newList = append(newList, v)
			}
		}
		schedules[day] = newList
		schedulesMu.Unlock()

		saveTimesToFile()
		addLog(fmt.Sprintf("WEB: api-timedel - %s", u.Username))

		w.Write([]byte("ok"))
	})))
	mux.HandleFunc("/api/files", auth(require(RoleViewer, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		files := listAllFiles()
		json.NewEncoder(w).Encode(files)
	})))
	mux.HandleFunc("/api/new-file", auth(require(RoleAdmin, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "no name", 400)
			return
		}
		if !strings.HasSuffix(name, ".txt") {
			name += ".txt"
		}

		f, err := os.Create(name)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		f.Close()

		addLog(fmt.Sprintf("WEB: api-newfile - %s", u.Username))
		w.Write([]byte("ok"))
	})))
	mux.HandleFunc("/api/load-file", auth(require(RoleAdmin, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		name := r.URL.Query().Get("name")

		loadTimesFromFile(name)

		addLog(fmt.Sprintf("WEB: api-loadfile - %s", u.Username))
		w.Write([]byte("ok"))
	})))
	mux.HandleFunc("/api/short-times", auth(require(RoleViewer, func(w http.ResponseWriter, r *http.Request, u WebUser) {

		shortTimesMu.RLock()
		defer shortTimesMu.RUnlock()

		var list []string
		for t := range shortTimes {
			list = append(list, t)
		}

		json.NewEncoder(w).Encode(list)
	})))
	mux.HandleFunc("/api/add-short-time", auth(require(RoleAdmin, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		t := strings.TrimSpace(r.URL.Query().Get("t"))

		parsed, err := time.Parse("15:04:05", t)
		if err != nil {
			http.Error(w, "invalid format", 400)
			return
		}

		timeStr := parsed.Format("15:04:05")

		shortTimesMu.Lock()
		shortTimes[timeStr] = true
		shortTimesMu.Unlock()

		saveAllConfig()
		addLog(fmt.Sprintf("WEB: api-shorttimeadd - %s", u.Username))
		w.Write([]byte("ok"))
	})))
	mux.HandleFunc("/api/delete-short-time", auth(require(RoleAdmin, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		t := strings.TrimSpace(r.URL.Query().Get("t"))

		shortTimesMu.Lock()
		delete(shortTimes, t)
		shortTimesMu.Unlock()

		loadAllConfig()
		addLog(fmt.Sprintf("WEB: api-shorttimedel - %s", u.Username))
		w.Write([]byte("ok"))
	})))

	mux.HandleFunc("/api/audio-schedules", auth(require(RoleViewer, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		audioSchedulesMu.RLock()
		defer audioSchedulesMu.RUnlock()
		result := make(map[string]string, len(audioSchedules))
		for t, filename := range audioSchedules {
			result[t] = filename
		}
		_ = json.NewEncoder(w).Encode(result)
	})))

	mux.HandleFunc("/api/local-audio-files", auth(require(RoleViewer, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		entries, err := os.ReadDir("sounds")
		if err != nil && !os.IsNotExist(err) {
			http.Error(w, "A helyi hangfájlok listája nem olvasható", http.StatusInternalServerError)
			return
		}
		files := make([]string, 0)
		for _, entry := range entries {
			if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".mp3") {
				continue
			}
			files = append(files, entry.Name())
		}
		_ = json.NewEncoder(w).Encode(files)
	})))

	mux.HandleFunc("/api/add-audio-schedule", auth(require(RoleOperator, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		t := strings.TrimSpace(r.URL.Query().Get("t"))
		localName := strings.TrimSpace(r.URL.Query().Get("file"))
		if _, err := time.Parse("15:04:05", t); err != nil {
			http.Error(w, "Hibás időpont", 400)
			return
		}
		if localName == "" || filepath.Base(localName) != localName || !strings.EqualFold(filepath.Ext(localName), ".mp3") {
			http.Error(w, "Csak a sounds mappában található helyi MP3 választható", 400)
			return
		}
		filename := filepath.Join("sounds", localName)
		info, err := os.Stat(filename)
		if err != nil || !info.Mode().IsRegular() {
			http.Error(w, "A helyi MP3 fájl nem található", 400)
			return
		}
		audioSchedulesMu.Lock()
		audioSchedules[t] = filename
		audioSchedulesMu.Unlock()
		saveAllConfig()
		addLog(fmt.Sprintf("WEB: audio schedule %s by %s", t, u.Username))
		w.Write([]byte("ok"))
	})))

	mux.HandleFunc("/api/delete-audio-schedule", auth(require(RoleOperator, func(w http.ResponseWriter, r *http.Request, u WebUser) {
		t := strings.TrimSpace(r.URL.Query().Get("t"))
		audioSchedulesMu.Lock()
		delete(audioSchedules, t)
		audioSchedulesMu.Unlock()
		saveAllConfig()
		w.Write([]byte("ok"))
	})))

	mux.HandleFunc("/api/add-toggle", auth(require(RoleOperator, func(w http.ResponseWriter, r *http.Request, u WebUser) {

		dtStr := strings.TrimSpace(r.URL.Query().Get("dt"))
		stateStr := strings.TrimSpace(r.URL.Query().Get("state"))

		t, err := time.Parse("060102 150405", dtStr)
		if err != nil {
			http.Error(w, "invalid datetime", 400)
			return
		}

		state := stateStr == "1"

		toggleMu.Lock()
		toggleQueue = append(toggleQueue, ScheduledToggle{
			Time:  t,
			State: state,
		})
		toggleMu.Unlock()
		addLog(fmt.Sprintf("WEB: api-addtoggle - %s", u.Username))
		w.Write([]byte("ok"))
	})))
	mux.HandleFunc("/api/delete-toggle", auth(require(RoleOperator, func(w http.ResponseWriter, r *http.Request, u WebUser) {

		idx, err := strconv.Atoi(r.URL.Query().Get("index"))
		if err != nil {
			http.Error(w, "invalid index", 400)
			return
		}

		toggleMu.Lock()
		defer toggleMu.Unlock()

		if idx < 0 || idx >= len(toggleQueue) {
			http.Error(w, "out of range", 400)
			return
		}

		toggleQueue = append(toggleQueue[:idx], toggleQueue[idx+1:]...)
		addLog(fmt.Sprintf("WEB: api-deltoggle - %s", u.Username))
		w.Write([]byte("ok"))
	})))
	mux.HandleFunc("/api/toggles", auth(require(RoleViewer, func(w http.ResponseWriter, r *http.Request, u WebUser) {

		toggleMu.Lock()
		defer toggleMu.Unlock()

		json.NewEncoder(w).Encode(toggleQueue)
	})))
	mux.HandleFunc("/api/users", auth(require(RoleViewer, func(w http.ResponseWriter, r *http.Request, u WebUser) {

		type SafeUser struct {
			Username string `json:"username"`
			Role     Role   `json:"role"`
		}

		webUsersMu.RLock()
		defer webUsersMu.RUnlock()

		out := make([]SafeUser, 0, len(webUsers))

		for _, usr := range webUsers {
			out = append(out, SafeUser{
				Username: usr.Username,
				Role:     usr.Role,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})))
	mux.HandleFunc("/api/add-user", auth(require(RoleAdmin, func(w http.ResponseWriter, r *http.Request, u WebUser) {

		username := r.URL.Query().Get("username")
		password := r.URL.Query().Get("password")
		role := Role(r.URL.Query().Get("role"))

		if username == "" || password == "" {
			w.Write([]byte("missing fields"))
			return
		}

		for _, usr := range webUsers {
			if usr.Username == username {
				w.Write([]byte("user already exists"))
				return
			}
		}

		hash, _ := bcrypt.GenerateFromPassword(
			[]byte(password),
			bcrypt.DefaultCost,
		)

		webUsers = append(webUsers, WebUser{
			Username:     username,
			PasswordHash: string(hash),
			Role:         role,
		})

		saveAllConfig()
		addLog(fmt.Sprintf("WEB: api-adduser - %s", u.Username))
		w.Write([]byte("ok"))

	})))
	mux.HandleFunc("/api/change-password", auth(func(w http.ResponseWriter, r *http.Request, u WebUser) {

		oldPass := r.URL.Query().Get("old")
		newPass := r.URL.Query().Get("new")

		if oldPass == "" || newPass == "" {
			http.Error(w, "missing fields", http.StatusBadRequest)
			return
		}

		err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(oldPass))
		if err != nil {
			http.Error(w, "invalid password", http.StatusUnauthorized)
			return
		}

		newHashBytes, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "hash error", http.StatusInternalServerError)
			return
		}
		newHash := string(newHashBytes)

		configMu.Lock()
		defer configMu.Unlock()

		data, err := os.ReadFile(configPath)
		if err != nil {
			http.Error(w, "config read error", http.StatusInternalServerError)
			return
		}

		lines := strings.Split(string(data), "\n")

		targetPrefix := "web_user=" + u.Username + "|"

		updated := false

		for i, line := range lines {
			if strings.HasPrefix(line, targetPrefix) {
				parts := strings.Split(line, "|")
				if len(parts) < 3 {
					http.Error(w, "invalid config format", http.StatusInternalServerError)
					return
				}

				lines[i] = parts[0] + "|" + newHash + "|" + parts[2]
				updated = true
				break
			}
		}

		if !updated {
			http.Error(w, "user not found in config", http.StatusNotFound)
			return
		}

		err = os.WriteFile(configPath, []byte(strings.Join(lines, "\n")), 0600)
		if err != nil {
			http.Error(w, "config write error", http.StatusInternalServerError)
			return
		}

		loadAllConfig()

		addLog(fmt.Sprintf("WEB: api-change-password - %s", u.Username))
		w.Write([]byte("ok"))
	}))
	mux.HandleFunc("/api/delete-user", auth(require(RoleAdmin, func(w http.ResponseWriter, r *http.Request, u WebUser) {

		username := r.URL.Query().Get("username")

		var newUsers []WebUser

		for _, usr := range webUsers {
			if usr.Username != username {
				newUsers = append(newUsers, usr)
			}
		}

		webUsers = newUsers

		saveAllConfig()
		addLog(fmt.Sprintf("WEB: api-deluser - %s", u.Username))
		w.Write([]byte("ok"))

	})))
	mux.HandleFunc("/ws", auth(func(w http.ResponseWriter, r *http.Request, u WebUser) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		wsMu.Lock()
		wsClients[conn] = true
		wsMu.Unlock()

		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				break
			}
		}

		wsMu.Lock()
		delete(wsClients, conn)
		wsMu.Unlock()
		conn.Close()
	}))
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		filePath := "br.ico"

		f, err := os.Open(filePath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()

		stat, err := f.Stat()
		if err != nil {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "image/x-icon")
		http.ServeContent(w, r, "br.ico", stat.ModTime(), f)
	})

	var serverStartedAt = time.Now()

	var webAddr string
	host := "0.0.0.0"
	if webLocalOnly {
		host = "127.0.0.1"
	}

	webAddr = host + ":" + webPort

	webServer = &http.Server{
		Addr: webAddr,

		ErrorLog: log.New(io.Discard, "", 0),

		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			w.Header().Set("Server", "BellRinger/IWS 11 SECURE")
			w.Header().Set("X-Backend-Server", "BellRinger/IWS 11 SECURE")
			w.Header().Set("X-Started-At", serverStartedAt.Format(time.RFC3339))

			mux.ServeHTTP(w, r)
		}),
		TLSConfig: func() *tls.Config {

			priv, _ := rsa.GenerateKey(rand.Reader, 2048)

			serialNumber, _ := rand.Int(rand.Reader, big.NewInt(1<<62))

			template := x509.Certificate{
				SerialNumber: serialNumber,
				Subject: pkix.Name{
					CommonName: "bellringer.local",
				},
				NotBefore: time.Now(),
				NotAfter:  time.Now().AddDate(10, 0, 0),

				KeyUsage: x509.KeyUsageKeyEncipherment |
					x509.KeyUsageDigitalSignature,

				ExtKeyUsage: []x509.ExtKeyUsage{
					x509.ExtKeyUsageServerAuth,
				},
			}

			derBytes, _ := x509.CreateCertificate(
				rand.Reader,
				&template,
				&template,
				&priv.PublicKey,
				priv,
			)

			certPEM := pem.EncodeToMemory(&pem.Block{
				Type:  "CERTIFICATE",
				Bytes: derBytes,
			})

			keyPEM := pem.EncodeToMemory(&pem.Block{
				Type:  "RSA PRIVATE KEY",
				Bytes: x509.MarshalPKCS1PrivateKey(priv),
			})

			cert, _ := tls.X509KeyPair(certPEM, keyPEM)

			return &tls.Config{
				Certificates: []tls.Certificate{cert},
			}
		}(),
	}

	webOn = true

	go func() {
		if err := webServer.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
}

func broadcastStatus() {
	eventStr, nextTime, ok := getNextEvent()

	var countdown string
	if ok {
		diff := time.Until(nextTime)
		if diff < 0 {
			diff = 0
		}
		countdown = fmt.Sprintf("%02d:%02d:%02d",
			int(diff.Hours()),
			int(diff.Minutes())%60,
			int(diff.Seconds())%60,
		)
	} else {
		countdown = "SOHA"
	}

	if !enabled {
		eventStr = "SOHA (tiltva)"
		countdown = "SOHA"
	}

	data := map[string]interface{}{
		"enabled":     enabled,
		"pulseMode":   pulseMode,
		"status":      statusText,
		"time":        time.Now().Format("15:04:05"),
		"currentFile": currentTimeFile,
		"nextEvent":   eventStr,
		"countdown":   countdown,
	}

	jsonData, _ := json.Marshal(data)

	wsMu.Lock()
	defer wsMu.Unlock()

	for conn := range wsClients {
		err := conn.WriteMessage(websocket.TextMessage, jsonData)
		if err != nil {
			conn.Close()
			delete(wsClients, conn)
		}
	}
}
