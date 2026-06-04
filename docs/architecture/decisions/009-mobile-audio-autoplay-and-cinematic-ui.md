# ADR 009: Mobile Audio Autoplay Bypass and Cinematic UI

## Status
Accepted

## Context
A core requirement of the **Speaking Hearts** system is to deliver real-time, translated synthetic speech (TTS) directly to guests' personal mobile devices over WebSockets. Simultaneously, the system must provide a readable history of the ceremony's subtitles. However, modern mobile browsers—specifically iOS Safari and Android Chrome—enforce strict "Autoplay" policies that block programmatic audio playback (e.g., via the Web Audio API or `<audio>` elements) unless it is initiated by an explicit, direct user interaction (such as a `click` or `touchstart` event). 

Without a strategic workaround, guests would see the subtitles but hear no audio, rendering the TTS feature non-functional on mobile platforms.

## Decision
We implemented a two-fold solution involving a specific UI pattern and a gesture-based initialization:

1.  **Infinite Cinematic Wheel UI:** Instead of a static display, we developed a vertically scrollable "wheel" that stores the full session history. This allows guests to catch up on missed content while keeping the newest translation prominent.
2.  **Mandatory Interaction Overlay:** We implemented a full-screen, high-fidelity overlay with a "Tap to Join Audio" button. 
    *   This button acts as the **explicit user gesture** required by the browser.
    *   Upon clicking, the JavaScript initializes (resumes) the `AudioContext` and performs a "silent play" on the hidden `<audio>` element to unlock it for future programmatic updates.
    *   Only after this interaction is the WebSocket connection established and the overlay faded out.

## Rationale
*   **Browser Compliance:** This approach strictly adheres to modern web security and accessibility standards while bypassing the technical limitations of mobile audio playback.
*   **User Experience:** By framing the interaction as "Joining the Audio," the requirement feels like a natural part of the onboarding process rather than a technical hurdle.
*   **Data Integrity:** The "Infinite Wheel" ensures that even if a guest joins mid-ceremony or experiences a temporary network drop, the full transcript remains accessible.
*   **Low Complexity:** Utilizing a simple overlay and a hidden `<audio>` element avoids the overhead of complex third-party streaming libraries, maintaining the "Vanilla JS" philosophy (see [ADR 003](003-frontend-vanilla-js.md)).

## Consequences
*   **Mandatory Interaction:** Guests must interact with the screen once before they can hear or see any content. This is a deliberate trade-off to ensure audio functionality.
*   **State Management:** The frontend must manage a local array of phrases for the "Infinite Wheel," increasing memory usage slightly over time, though this is negligible for standard-length ceremonies.
*   **Mobile-First Design:** This decision solidifies the "Subtitle Screen" as a mobile-optimized interface, ensuring broad accessibility for all event attendees.
