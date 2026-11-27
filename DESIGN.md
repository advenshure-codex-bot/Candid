# Candid design

Candid tests whether a video model can find moments worth keeping as photographs and pinpoint a good frame. The prototype should tell us how often the picks are worth keeping, what we miss, and what continuous processing would cost. It is also a chance to learn Go through a tool we can use and inspect locally. [Project brief](AGENTS.md)

This is the initial design. Update it when implementation or photo review changes a decision. Record the run and finding that prompted the change so we can revisit it later.

## Shape of the prototype

Build a Go CLI with the standard library, FFmpeg and FFprobe for media, and one OpenRouter client configured for each model. Keep the first path sequential and process one clip at a time. Use `net/http` for inference and `html/template` for a gallery that opens locally. Keep the model client behind a small interface so the same pipeline can run with fixture responses.

Start with `cmd/candid` as the entry point. Separate media, inference, orchestration, and gallery code under `internal/` as those responsibilities take shape. Keep the photographic criteria in `skills/candid-selection/SKILL.md` so they can change independently of the pipeline.

## From clip to photograph

1. Select a 10-second window. Encode one compact portrait MP4, bake in the display orientation, remove audio and source metadata, and verify the output with FFprobe. Keep the original recording untouched.
2. Send identical clip bytes, selection criteria, and response expectations to both models. The rubric favors expressive and meaningful moments, including quiet ones, and asks the model to consider blur, awkward expressions, obscured faces, and redundant picks. Emotional significance carries more weight than technical perfection.
3. Accept zero to three picks per model as a starting limit. Each pick contains a clip-relative offset in milliseconds, a score, and a short rationale. Validate the response before extraction. An empty selection is a valid result and a malformed response is a run error.
4. Map each offset back to the original timeline. Extract the corresponding frame at native resolution and record both the requested timestamp and the timestamp of the frame actually extracted. Verify time mapping and rotation against synthetic footage with known frame times.
5. Generate a gallery with each model's frames, rationale, timestamps, and run status. Allow model names to be hidden during photo rating. Keep agreement between models visible when names are revealed. When windows overlap, deduplicate within each model while retaining the source picks so we can inspect what was merged.

Write a manifest, gallery, and generated media under the ignored `runs/` directory. Record the source interval, clip and rubric hashes, encoding settings, requested model and actual provider, relevant request parameters, model results, usage, billed cost when available, latency, and failures. Keep credentials and encoded video payloads out of logs.

## Live inference boundaries

| Model | OpenRouter ID | Advertised input / output per million tokens, Nov. 26, 2026 |
| --- | --- | --- |
| Perceptron Mk1.5 | `perceptron/perceptron-mk1.5` | $0.15 / $1.50. [Model listing](https://openrouter.ai/perceptron/perceptron-mk1.5) |
| Gemini 3.1 Flash Lite | `google/gemini-3.1-flash-lite` | $0.25 / $1.50. [Model listing](https://openrouter.ai/google/gemini-3.1-flash-lite) |

Both model listings advertise native video input. Send local clips inline through the inference API. Check the exact route, capabilities, and price before the live trial. Use the current account's hard zero data retention and no-training policy. If either model has no eligible endpoint, report the blocked model and stop the comparison. OpenRouter documents that some Gemini routes use Safety Retention, so eligibility for both models under this account still needs to be verified. Obtain permission for the specific clip and routes before sending identifiable family footage. [Video input](https://openrouter.ai/docs/guides/overview/multimodal/videos) · [Retention controls](https://openrouter.ai/docs/guides/features/zdr)

Bound the initial trial to one clip, with explicit limits on requests, clip size, and output tokens. Set request timeouts and support cancellation. Count retries against the request limit and treat a timeout as potentially billable. Estimate spend before processing and record actual billed usage when available.

## Build and evaluation sequence

0. **Verify dependencies.** On Nov. 26, 2026, Go 1.27.4 compiled and ran a standard library program on the Mac mini. FFmpeg and FFprobe 9.1 encoded and verified a silent 10-second H.264 clip and extracted a JPEG from it. The preflight used synthetic footage and the tools already installed. If a required shared tool is missing in a later session, report the tool and the install needed from the separate admin account. Use project or temporary directories for project dependencies and caches.
1. **Build the local clip-to-gallery path.** Use synthetic footage and fixture selections. Verify clip duration, orientation, audio and metadata removal, timestamp mapping, and extraction at source resolution.
2. **Exercise the inference contract.** Use a local test server or fixtures to check request encoding, valid empty responses, bad output, out-of-range timestamps, rate limits, timeouts, and cancellation.
3. **Run the one-clip comparison.** After route verification and any required upload approval, test both models on the same 10-second input. Review the gallery and check the results, usage, and cost before increasing the sample.
4. **Review a small, varied sample.** Include expressive interaction, quiet moments, motion, and footage with no keeper. Mark interesting moments before looking at model picks to measure misses. Rate whether the event was found and whether its chosen frame is worth keeping. Track false positives, timestamp error, cost per unique minute of source footage, and end-to-end latency. Treat model scores as ranking signals within each model.
5. **Try rolling windows once the comparison is working.** Use 10-second clips with an eight-second stride. Add bounded workers and backpressure when there are enough clips to benefit. Measure how many unique source seconds the pipeline handles per wall-clock second. Keep the full recording out of scope until integration, parsing, the rubric, and spending controls have been validated.

For each slice, pick an observable outcome, run the relevant checks, inspect the artifact, and record what changed in the design. The first implementation target is the local gallery from a synthetic clip and fixture responses. The first live trial will show whether both routes accept the chosen clip and what they charge. The sample review will guide changes to the rubric, clip encoding, and timestamp tolerance.

## Findings from implementation

**Nov. 26, 2026.** The local slice runs through the CLI and produces a gallery, manifest, and two fixture picks per model. The integration test uses a 12-second source with a 90° display rotation, audio, a metadata marker, and colored markers that appear for exactly one frame. It verifies that the derivative starts two seconds into the source, plays upright for ten seconds without audio or the planted metadata, and that the stills are upright at native resolution. The 9.531-second source request extracted the next frame at 9.533333 seconds, so the manifest records the requested and decoded times separately. This evidence covers the zero-based 30 FPS synthetic source. Live inference and the timing of the original recording remain unverified.
