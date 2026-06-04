/**
 * Speaking Hearts - Admin Broadcaster Logic
 * Manages live audio acquisition, 3-second buffering, and WebSocket streaming.
 */

const CONFIG = {
    TARGET_SAMPLE_RATE: 16000,
    BUFFER_SIZE: 4096,
    SEND_INTERVAL_SECONDS: 3 // Accumulate 3 seconds of audio before sending to Whisper
};

let socket = null;
let audioContext = null;
let scriptProcessor = null;
let mediaStreamSource = null;
let isBroadcasting = false;

// Audio Accumulation Buffer
const SAMPLES_PER_PAYLOAD = CONFIG.TARGET_SAMPLE_RATE * CONFIG.SEND_INTERVAL_SECONDS;
let sampleBuffer = new Float32Array(SAMPLES_PER_PAYLOAD);
let bufferIndex = 0;

// DOM Elements
const startBtn = document.getElementById('start-btn');
const stopBtn = document.getElementById('stop-btn');
const langSelect = document.getElementById('lang-select');
const statusDot = document.getElementById('status-dot');
const statusText = document.getElementById('status-text');

function getWebSocketUrl() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = window.location.host || 'localhost:8080';
    const lang = langSelect.value;
    return `${protocol}//${host}/ws?client_id=admin_mic&role=broadcaster&lang=${lang}`;
}

function updateStatus(text, dotClass) {
    statusText.innerText = text;
    statusDot.className = `w-3 h-3 rounded-full ${dotClass} ${text === 'Connected' ? '' : 'animate-pulse'}`;
}

function updateUI(active) {
    startBtn.disabled = active;
    stopBtn.disabled = !active;
    langSelect.disabled = active;

    if (active) {
        startBtn.classList.add('opacity-50');
        stopBtn.classList.remove('opacity-50');
    } else {
        startBtn.classList.remove('opacity-50');
        stopBtn.classList.add('opacity-50');
    }
}

async function startBroadcasting() {
    try {
        // 1. Get Microphone Access FIRST
        const stream = await navigator.mediaDevices.getUserMedia({ 
            audio: {
                echoCancellation: true,
                noiseSuppression: true,
                autoGainControl: true
            } 
        });

        // 2. Open WebSocket
        const url = getWebSocketUrl();
        socket = new WebSocket(url);
        socket.binaryType = 'arraybuffer';

        socket.onopen = () => {
            updateStatus('Connected', 'bg-blue-500');
            isBroadcasting = true;
            updateUI(true);
            bufferIndex = 0; // Reset buffer
            
            // 3. Start Audio Pipeline
            audioContext = new (window.AudioContext || window.webkitAudioContext)({
                sampleRate: CONFIG.TARGET_SAMPLE_RATE
            });

            mediaStreamSource = audioContext.createMediaStreamSource(stream);
            scriptProcessor = audioContext.createScriptProcessor(CONFIG.BUFFER_SIZE, 1, 1);

            scriptProcessor.onaudioprocess = (event) => {
                if (!isBroadcasting || socket.readyState !== WebSocket.OPEN) return;

                const float32Data = event.inputBuffer.getChannelData(0);
                
                // Accumulate audio data into our 3-second buffer
                for (let i = 0; i < float32Data.length; i++) {
                    sampleBuffer[bufferIndex++] = float32Data[i];
                    
                    // When we hit 3 seconds of audio, convert and send!
                    if (bufferIndex >= SAMPLES_PER_PAYLOAD) {
                        const int16Data = convertFloat32ToInt16(sampleBuffer);
                        socket.send(int16Data.buffer);
                        bufferIndex = 0; // Reset index to start filling again
                    }
                }
            };

            mediaStreamSource.connect(scriptProcessor);
            scriptProcessor.connect(audioContext.destination);
            console.log('Broadcasting live in 3-second chunks!');
        };

        socket.onclose = () => stopBroadcasting();
        socket.onerror = () => stopBroadcasting();

    } catch (err) {
        console.error('Microphone acquisition failed:', err);
        alert('Microphone access is required for broadcasting.');
        updateUI(false);
    }
}

function stopBroadcasting() {
    isBroadcasting = false;

    if (scriptProcessor) {
        scriptProcessor.disconnect();
        scriptProcessor = null;
    }
    if (mediaStreamSource) {
        mediaStreamSource.mediaStream.getTracks().forEach(track => track.stop());
        mediaStreamSource.disconnect();
        mediaStreamSource = null;
    }
    if (audioContext && audioContext.state !== 'closed') {
        audioContext.close();
    }
    if (socket && socket.readyState === WebSocket.OPEN) {
        socket.close();
    }

    updateStatus('Disconnected', 'bg-slate-700');
    updateUI(false);
}

function convertFloat32ToInt16(buffer) {
    let l = buffer.length;
    const res = new Int16Array(l);
    while (l--) {
        let s = Math.max(-1, Math.min(1, buffer[l]));
        res[l] = s < 0 ? s * 0x8000 : s * 0x7FFF;
    }
    return res;
}

// Event Listeners
startBtn.addEventListener('click', startBroadcasting);
stopBtn.addEventListener('click', stopBroadcasting);