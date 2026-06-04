/**
 * Speaking Hearts - Cinematic Infinite Wheel Receiver
 * Handles real-time subtitle orchestration, audio playback, and scroll management.
 */

const CONFIG = {
    WEBSOCKET_URL: (lang) => {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const host = window.location.host || 'localhost:8080';
        return `${protocol}//${host}/ws?client_id=screen&role=listener&lang=${lang}`;
    },
    RECONNECT_DELAY: 3000,
    AUTO_SCROLL_THRESHOLD: 100 // Pixels from bottom to trigger auto-scroll
};

let socket = null;
let phraseHistory = []; // Stores all valid phrases for the current session
let isAutoScrollPaused = false;

// DOM Elements
const audioOverlay = document.getElementById('audio-overlay');
const joinBtn = document.getElementById('join-btn');
const langSelect = document.getElementById('lang-select');
const scrollContainer = document.getElementById('scroll-container');
const subtitleWheel = document.getElementById('subtitle-wheel');
const jumpBtn = document.getElementById('jump-btn');
const audioPlayer = document.getElementById('audio-player');
const statusDot = document.getElementById('status-dot');
const statusText = document.getElementById('status-text');
const timestampEl = document.getElementById('timestamp');

/**
 * Initializes the WebSocket connection.
 */
function connect() {
    if (socket) {
        socket.close();
    }

    const url = CONFIG.WEBSOCKET_URL(langSelect.value);
    console.log(`Connecting to Cinematic Receiver: ${url}`);
    
    socket = new WebSocket(url);

    socket.onopen = () => {
        updateStatus('Connected', 'bg-stone-500');
    };

    socket.onmessage = (event) => {
        try {
            const data = JSON.parse(event.data);
            processIncomingPayload(data);
        } catch (err) {
            console.error('Failed to parse incoming payload:', err);
        }
    };

    socket.onclose = () => {
        updateStatus('Offline', 'bg-stone-900');
        setTimeout(connect, CONFIG.RECONNECT_DELAY);
    };

    socket.onerror = () => {
        updateStatus('Error', 'bg-red-950');
    };
}

/**
 * Updates the UI status indicator.
 */
function updateStatus(text, dotClass) {
    statusText.innerText = text;
    statusDot.className = `w-2 h-2 rounded-full ${dotClass}`;
}

/**
 * Filters hallucinations and updates the UI and Audio.
 */
function processIncomingPayload(payload) {
    const targetLang = langSelect.value;
    const translation = payload.translations ? payload.translations[targetLang] : null;
    const rawText = (translation && translation.text) ? translation.text : payload.original_text;

    // --- Hallucination Filter ---
    const cleanText = rawText.trim();
    const isHallucination = 
        !cleanText || 
        cleanText === "[BLANK_AUDIO]" || 
        cleanText.toLowerCase().includes("foreign language") ||
        (cleanText.startsWith("[") && cleanText.endsWith("]"));

    if (isHallucination) {
        console.log(`Ignored hallucination: "${cleanText}"`);
        return;
    }

    // Update global session metadata
    if (payload.timestamp) {
        timestampEl.innerText = payload.timestamp;
    }

    // Store and render the new phrase
    phraseHistory.push(cleanText);
    renderPhrases();

    // Auto-scroll to the newest phrase
    if (!isAutoScrollPaused) {
        scrollToBottom();
    }

    // Play synthesized audio
    if (translation && translation.audio) {
        playBase64Audio(translation.audio);
    }
}

/**
 * Renders the entire phrase history with cinematic styling.
 */
function renderPhrases() {
    subtitleWheel.innerHTML = '';
    
    phraseHistory.forEach((text, index) => {
        const isLatest = index === phraseHistory.length - 1;
        const p = document.createElement('div');
        
        p.className = 'subtitle-item text-center w-full max-w-2xl px-4 transition-all duration-700';
        p.innerText = text;

        if (isLatest) {
            // Newest phrase: Prominent and focused
            p.classList.add('text-3xl', 'md:text-5xl', 'font-bold', 'text-white', 'opacity-100');
        } else {
            // Older phrases: Slate colored and dimmed
            p.classList.add('text-xl', 'md:text-2xl', 'text-stone-500', 'opacity-50');
        }

        subtitleWheel.appendChild(p);
    });
}

/**
 * Decodes and plays synthetic audio from Base64.
 */
function playBase64Audio(base64String) {
    try {
        const binaryString = atob(base64String);
        const bytes = new Uint8Array(binaryString.length);
        for (let i = 0; i < binaryString.length; i++) {
            bytes[i] = binaryString.charCodeAt(i);
        }
        
        const blob = new Blob([bytes], { type: 'audio/wav' });
        const url = URL.createObjectURL(blob);
        
        audioPlayer.src = url;
        audioPlayer.play().catch(e => {
            console.warn('Audio playback inhibited. User interaction required.', e);
        });
        
        audioPlayer.onended = () => URL.revokeObjectURL(url);
    } catch (err) {
        console.error('Audio decoding error:', err);
    }
}

/**
 * Handles smooth scrolling to the bottom of the container.
 */
function scrollToBottom() {
    scrollContainer.scrollTo({
        top: scrollContainer.scrollHeight,
        behavior: 'smooth'
    });
}

/**
 * Scroll Detection: Manages the "Jump to Present" button state.
 */
scrollContainer.addEventListener('scroll', () => {
    const distanceFromBottom = scrollContainer.scrollHeight - scrollContainer.scrollTop - scrollContainer.clientHeight;
    
    if (distanceFromBottom > CONFIG.AUTO_SCROLL_THRESHOLD) {
        // User has scrolled up
        isAutoScrollPaused = true;
        jumpBtn.classList.remove('opacity-0', 'translate-y-4');
        jumpBtn.classList.add('opacity-100', 'translate-y-0');
    } else {
        // User is at the bottom
        isAutoScrollPaused = false;
        jumpBtn.classList.add('opacity-0', 'translate-y-4');
        jumpBtn.classList.remove('opacity-100', 'translate-y-0');
    }
});

/**
 * Jump to Present: Resets scroll and hides the button.
 */
jumpBtn.addEventListener('click', () => {
    isAutoScrollPaused = false;
    scrollToBottom();
});

/**
 * Audio Activation: Unlocks the audio context and fades the overlay.
 */
joinBtn.addEventListener('click', () => {
    // Attempt to play empty sound to unlock AudioContext on mobile
    audioPlayer.play().catch(() => {});
    
    // Fade out overlay
    audioOverlay.classList.add('opacity-0', 'pointer-events-none');
    setTimeout(() => audioOverlay.remove(), 1000);
    
    // Start connection
    connect();
});

// Reconnect on language change
langSelect.addEventListener('change', () => {
    phraseHistory = []; // Optional: Clear history on lang switch
    connect();
});
