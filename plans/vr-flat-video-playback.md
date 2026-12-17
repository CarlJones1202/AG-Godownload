# VR Flat Video Playback

Status: Completed (2026-12-17)

## Problem and outcome

VR-tagged videos currently open in a stylized preview and require an external A-Frame scene to watch. Make the ordinary rectangular video player the default so these videos can be watched with the same playback controls as other videos.

## Scope and non-goals

- For side-by-side VR videos, show only the right-eye half in the standard player, scaled without stretching.
- Keep the immersive VR viewer available as an optional action for VR-tagged videos.
- Do not alter VR metadata, video files, or backend behavior.
- Do not add a new media-rendering dependency.

## Acceptance criteria

- VR 180 and VR 360 side-by-side videos open on the right eye in the standard player with seeking, volume, speed, fullscreen, and thumbnail controls.
- VR-tagged videos still offer an optional immersive viewer.
- Non-VR playback behavior remains unchanged.

## Implementation and validation

- Remove the VR-only preview gate in `VideoPlayer`, crop the right half of side-by-side videos, and expose the existing immersive viewer as an optional control.
- Completed: VR videos use the standard player by default, show the right-eye half, and retain an optional immersive-view button. Removed the nested viewer's duplicate body-scroll lock so closing it does not unlock the parent player.
- Validation: frontend TypeScript/Vite production build passed; ESLint passed for both changed player components.

## Risks and constraints

- The single-eye crop does not dewarp fisheye or panoramic lens distortion.
