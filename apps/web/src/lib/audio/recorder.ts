// Browser voice recorder for the exercise loop.
//
// One getUserMedia() per session (the mic permission prompt appears once even
// for a multi-rep exercise). Each take spins up a fresh MediaRecorder against
// the shared stream and resolves to a webm/opus (feature-detected) Blob. A
// parallel AnalyserNode drives a live 0..1 RMS amplitude stream for the
// WaveformPanel `live` variant — it is never connected to the audio output, so
// there is no echo.
//
// Consumed by the exercise route: create once, start()/stop() per rep,
// onAmplitude() for the live waveform, teardown() on destroy.

/** Thrown when the user denies mic access or no input device exists. */
export class RecorderPermissionError extends Error {
	constructor(message = 'Microphone access was denied or unavailable') {
		super(message);
		this.name = 'RecorderPermissionError';
	}
}

/** Thrown when the browser supports none of our candidate MediaRecorder mimes. */
export class RecorderUnsupportedError extends Error {
	constructor(message = 'No supported audio recording format in this browser') {
		super(message);
		this.name = 'RecorderUnsupportedError';
	}
}

/** Amplitude subscriber: receives a normalized 0..1 RMS level per animation frame. */
export type AmplitudeCallback = (level: number) => void;

export interface RecorderHandle {
	/** Begin a new take against the shared stream; starts the live amplitude loop. */
	start(): void;
	/** Stop the current take; resolves with the recorded audio Blob. */
	stop(): Promise<Blob>;
	/** Subscribe to live amplitude ticks; returns an unsubscribe function. */
	onAmplitude(cb: AmplitudeCallback): () => void;
	/** Release the mic and all audio resources. The handle is unusable afterwards. */
	teardown(): void;
	/** The negotiated MediaRecorder mime type (e.g. "audio/webm;codecs=opus"). */
	readonly mimeType: string;
}

// Candidate mimes in preference order; opus in webm first, ogg fallbacks last.
const MIME_CANDIDATES = [
	'audio/webm;codecs=opus',
	'audio/webm',
	'audio/ogg;codecs=opus',
	'audio/ogg'
];

function pickMimeType(): string {
	for (const mime of MIME_CANDIDATES) {
		if (MediaRecorder.isTypeSupported(mime)) {
			return mime;
		}
	}
	throw new RecorderUnsupportedError();
}

/**
 * Acquire the mic once, negotiate a recording mime, and wire up the live
 * amplitude analyser. Rejects with RecorderPermissionError on a denied/absent
 * device and RecorderUnsupportedError when no candidate mime is available.
 */
export async function createRecorder(): Promise<RecorderHandle> {
	// Feature-detect the mime before touching the mic so an unsupported browser
	// fails without a needless permission prompt.
	const mimeType = pickMimeType();

	let stream: MediaStream;
	try {
		stream = await navigator.mediaDevices.getUserMedia({ audio: true });
	} catch (err) {
		if (
			err instanceof DOMException &&
			(err.name === 'NotAllowedError' || err.name === 'NotFoundError')
		) {
			throw new RecorderPermissionError(err.message);
		}
		throw err;
	}

	// Live amplitude graph: source -> analyser, NOT connected to destination
	// (connecting to the speakers would echo the mic back to the user).
	const audioContext = new AudioContext();
	const source = audioContext.createMediaStreamSource(stream);
	const analyser = audioContext.createAnalyser();
	analyser.fftSize = 256;
	source.connect(analyser);

	const timeDomain = new Uint8Array(analyser.fftSize);
	const subscribers = new Set<AmplitudeCallback>();
	let rafId: number | null = null;

	function emitAmplitude(): void {
		analyser.getByteTimeDomainData(timeDomain);
		// RMS of the samples centered around 128 (silence), normalized to 0..1.
		let sumSquares = 0;
		for (let i = 0; i < timeDomain.length; i++) {
			const centered = (timeDomain[i] - 128) / 128;
			sumSquares += centered * centered;
		}
		const rms = Math.sqrt(sumSquares / timeDomain.length);
		const level = Math.min(1, rms);
		for (const cb of subscribers) {
			cb(level);
		}
		rafId = requestAnimationFrame(emitAmplitude);
	}

	function startAmplitudeLoop(): void {
		if (rafId === null) {
			rafId = requestAnimationFrame(emitAmplitude);
		}
	}

	function stopAmplitudeLoop(): void {
		if (rafId !== null) {
			cancelAnimationFrame(rafId);
			rafId = null;
		}
	}

	let recorder: MediaRecorder | null = null;

	const handle: RecorderHandle = {
		mimeType,

		start() {
			// Fresh MediaRecorder per take against the shared stream.
			const chunks: Blob[] = [];
			recorder = new MediaRecorder(stream, { mimeType });
			recorder.ondataavailable = (event) => {
				if (event.data.size > 0) {
					chunks.push(event.data);
				}
			};
			// Stash the chunks on the instance so stop() can reach them.
			(recorder as MediaRecorder & { _chunks: Blob[] })._chunks = chunks;
			recorder.start();
			startAmplitudeLoop();
		},

		stop(): Promise<Blob> {
			const active = recorder;
			if (!active) {
				return Promise.reject(new Error('stop() called without an active take'));
			}
			return new Promise<Blob>((resolve, reject) => {
				active.onstop = () => {
					const chunks = (active as MediaRecorder & { _chunks: Blob[] })._chunks ?? [];
					resolve(new Blob(chunks, { type: mimeType }));
				};
				active.onerror = () => reject(new Error('Recording failed'));
				stopAmplitudeLoop();
				active.stop();
				recorder = null;
			});
		},

		onAmplitude(cb: AmplitudeCallback): () => void {
			subscribers.add(cb);
			return () => {
				subscribers.delete(cb);
			};
		},

		teardown() {
			stopAmplitudeLoop();
			subscribers.clear();
			try {
				source.disconnect();
			} catch {
				// already disconnected
			}
			if (audioContext.state !== 'closed') {
				void audioContext.close();
			}
			for (const track of stream.getTracks()) {
				track.stop();
			}
			recorder = null;
		}
	};

	return handle;
}
