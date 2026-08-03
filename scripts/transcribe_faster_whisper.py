#!/usr/bin/env python3
"""CPU transcription launcher used by the Linux faster-whisper adapter."""

import argparse
from pathlib import Path


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--audio", required=True)
    parser.add_argument("--model", default="base")
    parser.add_argument("--compute-type", default="int8")
    parser.add_argument("--cpu-threads", type=int, default=0)
    parser.add_argument("--language", default="")
    parser.add_argument("--output", required=True)
    args = parser.parse_args()

    try:
        from faster_whisper import WhisperModel
    except ModuleNotFoundError as err:
        raise SystemExit(
            "faster-whisper is not installed; run scripts/setup_env.sh --non-interactive"
        ) from err

    model_options = {
        "device": "cpu",
        "compute_type": args.compute_type,
    }
    if args.cpu_threads > 0:
        model_options["cpu_threads"] = args.cpu_threads
    model = WhisperModel(args.model, **model_options)
    segments, _ = model.transcribe(
        args.audio,
        language=args.language or None,
        vad_filter=False,
    )
    text = "\n".join(segment.text.strip() for segment in segments if segment.text.strip())
    if not text:
        raise SystemExit("faster-whisper returned an empty transcript")

    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(text + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
