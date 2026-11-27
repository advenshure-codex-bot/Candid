# Candid — Project Brief

## Objective

Build an experimental AI-powered candid photography pipeline that identifies genuinely interesting human moments in video footage and extracts album-worthy still photographs.

The eventual product could be a native mobile application that continuously maintains a 10-second video ring buffer, selectively saves interesting photographs, and discards everything else.

This prototype is intended to validate photographic judgment, inference economics, and processing feasibility before investing in mobile development. It is also explicitly a Go learning project.

## Environment

- Development and execution on the Mac mini.
- Go, favoring idiomatic patterns and the standard library.
- FFmpeg and FFprobe installed.
- OpenRouter for multimodal inference.
- Minimize third-party dependencies.

## Source Dataset

`IMG_0847.MOV` is already present locally.

- Duration: 16m 28.76s
- Resolution: 1080 × 1920 portrait (rotation metadata)
- Codec: H.264, 30 FPS
- Size: approximately 2 GB

Preserve the original file unchanged.

## Model Comparison

- **Perceptron Mk1.5:** Specialized video understanding and temporal event detection.
- **Gemini 3.1 Flash Lite:** General-purpose multimodal comparison baseline.

Verify current OpenRouter model IDs, native video support, pricing, and provider retention policies before implementation.

Both models should receive equivalent footage and selection criteria.

## Processing Pipeline

1. Simulate a rolling 10-second video buffer using the existing recording. Initially experiment with two-second window overlap.
2. Generate appropriately sized, audio-free inference clips with metadata stripped.
3. Submit clips to both models through a common Go interface.
4. Identify interesting moments and return structured timestamps, scores, and selection rationale.
5. Extract photographs at native resolution from the original footage.
6. Deduplicate overlapping selections.
7. Generate a local comparative HTML gallery.

## Photographic Judgment

Maintain an independently editable `skills/candid-selection/SKILL.md` defining what constitutes an interesting photograph.

Prioritize spontaneous laughter, expressive gestures, meaningful interactions, shared reactions, and authentic quiet moments. Penalize motion blur, awkward transitional expressions, chewing, obscured faces, and redundant selections.

Emotional significance should outweigh technical perfection. Activity alone does not constitute an interesting moment.

## Evaluation

- Subjective photographic quality and emotional significance.
- Missed interesting moments and false positives.
- Timestamp accuracy.
- Actual inference cost per minute of footage.
- Processing latency and sustainable throughput.
- Differences between specialist and generalist model selections.

## Engineering Principles

- Learn idiomatic Go through interfaces, goroutines, channels, bounded worker pools, backpressure, and context cancellation.
- Keep processing memory-bounded.
- Make runs reproducible and model configurations interchangeable.
- Implement sensible timeouts, retries, and structured logging.
- Keep footage, generated photographs, API credentials, and inference artifacts out of Git.
- Obtain permission before uploading identifiable family footage to external providers.
- Avoid premature abstraction, custom model training, databases, and mobile development.

## Initial Milestone

Implement the smallest end-to-end vertical slice: process a single 10-second clip through both models, extract their selected photographs, and compare results.

Do not process the entire recording until the model integrations, response parsing, photographic criteria, and cost controls have been validated.
