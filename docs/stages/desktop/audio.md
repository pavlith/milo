# Desktop Audio

[Architecture](../../ARCHITECTURE.md#desktop-audio) · [AI Assistant](agent.md#voice-and-audio) · [Module APIs](../../MODULES.md#audio)

## AU00–AU03 · Dictation and playback

The microphone button requests access on click. Dictation records a maximum of 60 seconds and 8 MiB, then submits a completed recording only when the user confirms the recording with Stop. Transcription appends to the editable draft. Cancel, timeouts, chat changes and device loss discard the recording. MediaRecorder selects a supported format at runtime. Completed assistant messages can be read aloud on demand. The Workbench bounds response decoding, holds at most one speech blob URL and revokes it on replacement, cancellation and view disposal. Audio is held in memory during both operations.

Milo uses the pinned Wails runtime ceiling of 64 MiB for assembled RPC bodies and applies smaller Audio-specific limits to encoded and decoded payloads. The pinned Wails WebKitGTK handler grants the app window's default microphone request on Linux. Milo explicitly denies camera capture. Native microphone access still depends on the system, hardware and the WebView.

## AU04 · Settings and devices

Open **Settings → Audio**, enable audio and choose STT, TTS and Voice Conversation providers independently. The six sections cover General, Input, Output, Speech-to-Text, Text-to-Speech and Voice Conversation. Input and output default to the system devices. A missing selected device falls back to the system device on the next request. The Workbench monitors device changes and offers a local input meter and playback test. Unsupported device selection or processing is reported in Settings. A disconnected microphone discards the in-progress turn. An active voice session can reopen the selected or default device once.

For the OpenAI API, store a dedicated API key under General. Compatible endpoints accept HTTPS and loopback HTTP. Remote endpoints require their own key. The key is scoped to the current profile and endpoint by the OS vault, using Secret Service on Linux, Credential Manager on Windows and Keychain on macOS. Keys are write-only in the Workbench. **Test saved connection** checks access to the provider's model-list route. A compatible endpoint can be reachable without implementing model listing. Audio settings identify loopback and external transfers.

Development and headless deployments may supply `MILO_AUDIO_BASE_URL`, `MILO_AUDIO_API_KEY`, `MILO_AUDIO_TRANSCRIPTION_MODEL`, `MILO_AUDIO_SPEECH_MODEL` and `MILO_AUDIO_VOICE`. Environment credentials only apply to their configured endpoint. The Audio API is configured independently of the chat provider and uses separate credentials. ChatGPT subscription accounts do not authorize audio API calls.

## AU05 · Voice Conversation

Select **OpenAI API** in Voice Conversation and use `gpt-live-transcribe`. Each voice turn streams mono 24 kHz PCM16 over bounded Wails RPC frames to the native OpenAI Realtime transcription socket. Client-side voice activity detection sends a short pre-roll and commits after a pause. The input socket emits partial and final transcript events. Only the final transcript enters the selected chat. Milo retries a failed connection handshake once before any audio is sent. A disconnect after streaming starts ends that turn without replay.

In voice mode, the microphone is released while the agent is working, awaiting confirmation or speaking. The existing Confirmation Card handles workspace and context approvals. Interrupt cancels the current reply and starts listening again. Mute releases the microphone until the user resumes. Stop cancels capture, model work and playback. Chat navigation and Workbench disposal release the session.

For automatic speech, enable **Read replies aloud in voice conversations**. OpenAI synthesis uses the Realtime audio-output contract with a synthesis-only request, for example `gpt-realtime-2.1-mini` and voice `marin`. Compatible REST and eSpeak outputs play from bounded buffers. Milo sends completed reply text with citation markers removed. The chat model keeps ownership of tools, permissions and history. Voice replies are AI-generated.

[OpenAI Realtime transcription](https://developers.openai.com/api/docs/guides/realtime-transcription) · [OpenAI Realtime audio output](https://developers.openai.com/api/docs/guides/realtime-conversations#working-with-audio-output-from-a-websocket)

## AU06 · Offline voice

Select **whisper.cpp** for STT and **eSpeak NG** for TTS. Install `whisper-cli`, `ffmpeg` and `espeak-ng` on PATH. The managed engines support x64 and ARM64 desktop systems. Choose an eSpeak voice installed on the system, such as `en` or `ru`. Milo uses cancellable processes with piped input and output and discards their diagnostic streams. Captured speech is never written to disk by Milo.

Install multilingual **tiny** (74.1 MiB) or **base** (141.1 MiB) from the STT section. Milo displays the size and requests confirmation before downloading from the pinned Hugging Face revision. Background Tasks shows progress and supports cancellation. Milo checks byte count and SHA‑256 before publishing the model under the profile's `audio/models` directory. A failed transfer leaves the prior models intact. The UI can remove a model after confirmation. The Linux package contains no engines or models.

To use offline conversation, choose **Offline conversation** and select a loopback OpenAI-compatible chat endpoint in AI Assistant. Configure the text endpoint with the existing `MILO_AI_BASE_URL` and `MILO_AI_MODEL` variables. Offline conversation also accepts explicitly configured loopback-compatible STT and TTS endpoints. Milo validates loopback at the native boundaries and disables HTTP proxying for those requests. When synthesis is disabled, an offline turn still returns the assistant's text. A configured local server is responsible for keeping its own traffic local.

whisper.cpp and eSpeak NG provide CPU inference and broad language coverage with a small integration surface. Faster-Whisper and OpenAI Whisper require separate Python runtimes. Piper and Kokoro are deployable through compatible local endpoints. Each external deployment manages its own models and engines.

[whisper.cpp](https://github.com/ggml-org/whisper.cpp) · [Model catalog](https://huggingface.co/ggerganov/whisper.cpp/tree/5359861c739e955e79d9a303bcbc70fb988958b1) · [Faster-Whisper](https://github.com/SYSTRAN/faster-whisper) · [OpenAI Whisper](https://github.com/openai/whisper) · [Piper](https://github.com/OHF-Voice/piper1-gpl) · [Kokoro](https://huggingface.co/hexgrad/Kokoro-82M)

## AU07 · Verification

Linux amd64 verification passed for Go unit and integration tests, the host and SDK race suites, all 383 Desktop frontend tests, localization, Svelte diagnostics, SDK and audio TypeScript checks, and the legacy and UI convention checks. Wails generation produced no binding drift. The frontend and production Desktop built, and the five first-party plugins were packaged. The `.deb` and `.tar.gz` passed the local package smoke and SHA‑256 verification. The system-wide APT install/remove smoke is reserved for a disposable hosted runner.

An isolated native WebKitGTK launch started and stopped the Audio module. Chromium exercised all six settings sections, save feedback, credential masking and microphone-test disposal with simulated Wails responses. A second Chromium smoke exercised the built AudioWorklet and MediaRecorder with synthetic microphone input. Real eSpeak NG, FFmpeg and whisper.cpp transcribed a synthetic utterance offline using the verified multilingual tiny model.

Standalone root `tsc` still reports implicit callback types in the existing plugin controller when invoked without Svelte processing. The Taskfile's Svelte TypeScript check and the focused audio `tsc` check passed. A physical microphone, playback on real output devices, an authenticated OpenAI session and Windows/macOS acceptance were outside the verified runs.
