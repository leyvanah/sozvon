# Differences from upstream Galène

Sozvon is a fork of [Galène](https://github.com/jech/galene).
Fork point: upstream commit `ba29f3d`; merged with upstream through
`9e03b36` (Galène 1.1+).

## Added

### SOZVON rebrand & monochrome UI

  * The client is named **SOZVON**. Page titles, the brand lockup, the dynamic
    room-title fallback and the invite share text carry it, and so — since the
    rename that went with going public — do the internal identifiers: the
    `window.Sozvon` global, the `sozvon.*` storage keys, the `/sozvon.apk`
    endpoint, the Go module path `github.com/leyvanah/sozvon`, the Android
    `applicationId` `org.sozvon.app`, the `sozvon` binary and the
    `sozvon.service` unit. The names inherited from upstream —
    `galene.css`, `galene.js`, `/galene-api`, and the `galenectl` tool — are
    deliberately **kept**, both to ease upstream merges and because a fork
    should not paint over what it did not write.

    Renaming those identifiers has migration consequences, and each is
    carried rather than dropped. Stored keys are moved by prefix on load
    (`theme-init.js`, which is blocking in the head of every page, so it runs
    before anything reads one), which keeps remembered logins, the operator's
    session and the theme and language preferences. A server installed under
    the old name is adopted by `contrib/install.sh`: the old unit is stopped
    and removed, `/opt/oryn` is moved to `/opt/sozvon` — one move, so the
    group files that hold the operator's password are never duplicated — and
    the old service account is dropped only after the tree has been chowned
    to the new one. The one thing that cannot be carried is the Android app:
    a changed `applicationId` is a different application to the system, so an
    existing install does not upgrade into it and its saved servers and
    pinned certificates do not come across.
  * **Mark** (`static/sozvon-mark.svg`): a handset standing on end, drawn as
    one unbroken line — identity v1.1, which replaced the linked-O mark of
    v1.0. It is painted as a CSS mask rather than drawn as an `<img>`, so it
    takes `currentColor` and one asset serves both themes. The wordmark stays
    live text at weight 300 (Inter Light), which keeps it selectable and
    localisable.

    The master is a *trace*: the identity has no vector original, so the
    outline was recovered from the raster along the half-intensity iso-line of
    its antialiased edge, and checked back against it by ink coverage rather
    than by counting thresholded pixels (1.5% mean difference). It is filled
    rather than stroked because the line in the master is not of one width.
    Everything else that carries the mark — the favicon, the desktop icon and
    the Android launcher icon — is generated from that one file by
    `contrib/build-mark-assets.py`, which also emits a **heavier cut for small
    sizes**: at 16px the master's hairline works out to a sixth of a pixel and
    the icon comes out an empty rounded square.

    **The mark trails the word.** Leading, it read as an icon announcing a
    name — the shape you scan past on the way to the words; trailing, the name
    is what you meet first and the handset closes it, the way a signature
    works. One lockup in three sizes, and all three follow: join screen,
    settings drawer, landing page. Two things had to change with it. The
    tracking is added *after* the last letter as well as between letters, so a
    trailing mark stood a whole step further off than the gap said — the
    tracking is a custom property now and a negative margin takes exactly it
    back, which also un-skewed the centred landing lockup. And the gap has a
    job it did not have on the other side: it must be clearly wider than the
    tracking, about twice, or the handset joins the word as a seventh letter.
    All three marks are also sized by height alone now, keeping the artwork's
    own 218:590 — the square boxes two of them sat in letterboxed a tall glyph,
    and on this side that padding fell between the word and the mark.
  * **Monochrome design system** in `common.css`: black, a grey ramp, and
    exactly three status colours reserved for state — never decoration.
    “Accent” is not a hue: an emphasised control *inverts* (fill `--accent`,
    text `--accent-contrast`), and because white cannot brighten, hover *dims*
    via `--accent-hover`. Depth on true black comes from `--border` hairlines
    rather than progressively lighter fills — but only where a line is
    carrying structure: the call screen's panels earn their edges from fills
    and `--panel-edge` instead (see *People & chat*).
  * Shape, type, motion and elevation are scales too: `--radius-*` (four
    steps), `--fs-*` (seven), `--t-*`/`--ease`, and `--shadow-1..3`,
    replacing twelve ad-hoc radii, twenty ad-hoc font sizes and seven ad-hoc
    shadows.
  * **Light theme**, chosen from *Appearance* in the settings drawer and in
    the landing page's corner: Auto (follows the operating system, and is the
    default), Light or Dark. An explicit choice persists under `sozvon-theme`
    and outranks the system from then on. `theme-init.js` resolves the three
    to one `data-theme` attribute on `<html>`, blocking in the head so the
    decision is made before the first paint; the light scale is a single
    `:root[data-theme="light"]` block in `common.css`.
    It is **not an inversion**: `#BDBDBD` reads 11.2:1 on black but 1.9:1 on
    white, so the two brand greys swap jobs, tertiary text takes a third
    value, and the status colours darken to ≈5:1 while keeping their hue.
    Values that are *differences* rather than colours each get their own
    token, because they cannot simply be listed twice: the card's top
    highlight, the placeholder tile's label shadow, and the first screen's
    film grain. Chrome printed over video (`--on-video`,
    `--on-video-scrim`) deliberately never flips — the surface underneath is
    someone's camera, not ours.
  * **Settings drawer** shows only camera, microphone, speaker and orientation;
    everything else folds into a native `<details>` — including the host's
    room controls (lock 1-on-1, knock sound), which are the first group inside
    it: they belong to the room rather than to this device, and an operator
    should not have to walk past eleven device knobs to reach them. The
    disclosure itself sits at the very foot, under appearance and language:
    what you opened the drawer for is above it, and this is what you go
    looking for.
  * **Fields are filled, not outlined** — every `.form-control` and `.select`,
    the drawer's on/off switches, the invite dialog's inputs. A column of five
    outlined selects reads as five boxes with labels between them rather than
    as a list of settings; a fill one step off the card (`--surface-3`, the
    step the chat composer already used) says "field" without drawing a frame.
    The border stays declared and transparent, so focus can colour it in
    without the control resizing, and focus is now the only state that draws
    an edge. Two doubled hairlines went with it: the drawer header's rule was
    landing on top of the content's, and the app section drew a divider its
    own legend was already drawing 8px away.
  * **Two shapes, one rhythm, one step larger.** The drawer sorts its rows
    into the only two kinds it has: a setting that holds a *value* — device,
    theme, language — is a quiet label with the control under it, spanning the
    column; a setting you *act on* — a switch, the rotate arrows — is a label
    on the left with its control on the right. Appearance and language used to
    be the second shape while being the first kind of thing, which is most of
    what looked disorderly. Every row now shares one left edge and one right
    edge. The spacing comes from
    two custom properties on the drawer (`--row-gap`, `--group-gap`) rather
    than from a number picked per rule, which is what had left the column
    uneven. And the type goes up a step for reading rather than scanning:
    controls at the interface's body size, labels one below it, group headers
    one below that. The segmented controls take equal thirds instead of thirds
    sized by their words (“Светлое” is wider than “Авто”) — in the drawer only:
    the same pill shares a line with the brand on the join card, where being
    stretched to the card's width shoved it across the logo. And the drawer is
    **320px, the width of the people + chat panel**, so the call sits between
    two columns of one width rather than two of nearly one.
  * **And then the drawer's remaining lines, all of them** — above every
    group header, above the appearance/language pair, above the disclosure,
    under the brand at the top. A panel of a dozen settings had a rule every
    few rows, each one saying what the space around a caps micro-header says
    on its own. Nothing moved closer together to pay for them: rows inside a
    group sit 12px apart where they sat 4, a group header claims 28px above
    itself where it claimed 16, and the gap between two groups is twice the
    gap inside one — which is the whole of what a divider was doing.
  * **Toasts** lost their frame with the fields, and then the colour with it:
    a coloured bar down the side of a grey slab was the only hue on the call
    screen, spent on separating messages that their own first three words
    separate. They are a surface, a shadow and a sentence.
  * **The 404 page had never been through any of this**, and its way back was
    invisible. The base rule set the button's fill and its text together; the
    Sozvon rule below it changed only the fill, to `--accent`. That was right
    while `--accent` was a violet gradient and wrong the moment the palette
    went monochrome — `--accent` became `#FFF`, the text stayed `--text`, which
    is also `#FFF`, and the label disappeared. Black on black in the light
    theme. It takes `--accent-contrast` now, which is what that token is for.
    Worth noting *why* the monochrome commit's own white-on-white audit missed
    it: that check read text-on-fill pairs **within a rule**, and here the fill
    and the text live in two, so the pair never formed. The rest of the page
    followed the others — no card, no `transform: scale(0.8)` shrinking the
    whole layout by a fifth, no paragraph pinned to 35% of the width, and no
    Font Awesome at all (three stylesheets and a webfont were being loaded for
    a single frown, which was also the only solid blob in an interface drawn
    from hairlines). What is left is the wordmark, the status code as a quiet
    stamp, one sentence and one way out.
  * **The join screen lost its card, by the same argument.** A panel earns an
    edge when it has to be told apart from something behind it, and this one
    sits alone on an empty page: the fill, the hairline and the drop shadow
    were drawing a box around the only thing on screen, which made the form
    read as a dialog dropped onto the page rather than as the page. Nothing
    replaces it — with the box gone the form has to hold itself, so it goes up
    a step and the space around it does the framing. The wordmark is a
    masthead rather than a card heading; the two fields put their label above
    a field big enough to be the thing you look at, instead of beside it in a
    3em column; the device-check toggles grow; and Connect spans the column as
    the one action on the screen. (The lockup itself changed at the same time,
    for all three screens that carry it — see *Mark*, above.)
  * **The stage column had no width below 1025px.** `flex: none` sized it by
    its content, and its content — the video grid — is absolutely positioned,
    so it measured zero. Everything drawn against the column collapsed with
    it: the empty-stage placeholder is `inset: 0` on that box, so its tiles
    came out four pixels square and a call where nobody had a camera showed
    nothing. The grid itself is positioned against the viewport, which is why
    one full-stage tile could survive while its neighbours vanished — the
    shape the bug took on screen.
  * **Tiles keep a usable size at any window size.** Both grids (the real one
    and the placeholder's) chose a square-ish number of columns from the
    participant count alone, so two people on a phone held upright were two
    195px chips side by side in an empty screen. The column count is now also
    bounded by what the width can carry — stacking them at 400px each instead
    — and the placeholder, which cannot scroll, caps its tiles to the height a
    row actually has, keeping their 16:9 shape rather than squashing them.
  * **Empty stage**: when the stage has no picture on it, it draws a tile per
    participant **who is not already on the screen** — same grid, surface and
    bottom label as a real video tile, with camera/microphone state inside it
    — instead of leaving an unexplained black rectangle. It says who is *not*
    showing a picture, which is why the exclusion matters: behind the
    self-thumbnail you would otherwise see your own face in the corner and a
    placeholder tile with your own name beside it. Governed by “display
    audio-only users”, the same setting that governs the real tiles.
  * Upstream attribution to Galène / Juliusz Chroboczek is kept in the footer.

### Video layout

  * **Grid / speaker view toggle**, with cleaner per-tile controls. The toggle
    now uses a **picture-in-picture glyph** for speaker view (a framed
    rectangle with an inset corner rectangle), instead of the old person icon
    that duplicated the participants toggle.
  * **Zoom-style speaker view** for 1-on-1 calls: the remote party fills the
    stage, self-view stays as a small tile.
  * **Draggable self-view**: in speaker view the self-thumbnail can be picked
    up and moved anywhere over the stage; it is kept on-screen on resize.
    Switching back to grid view re-flows every tile into the even grid, so a
    moved thumbnail no longer keeps its dragged position and skews the layout.
    Dragging is offered in **every view where the tile floats**, not only the
    1-on-1 one: the drag handler and the clamp-on-resize both used to test for
    the 1-on-1 speaker class alone, so in the multi-remote overlay the tile
    showed a `grab` cursor and could not be moved — and the relayout there
    snapped it back to its home corner rather than clamping it.
  * **Audio-only participants** are shown as tiles rather than hidden, so you
    can see who is connected without a camera.
  * **A muted microphone is visible to the room.** Muting only disables the
    local track — the stream stays published, which is what lets the
    microphone come back without renegotiating — so from every other screen
    nothing happened at all: their copy of your streams still said “audio”,
    and that is what the microphone indicator is derived from. A muted
    participant showed as unmuted everywhere but on their own screen. The
    state is now published as `data.muted` over the same per-user data channel
    the raised hand uses (no server change: a client may already `setdata` on
    itself), re-published on join because that data does not survive one, and
    read back as a `.user-muted` class on the participant's row.
  * **A silent microphone shows on the picture too.** A tile with a camera
    carries a red slashed-microphone mark beside the name while that person
    is muted (`data.muted`) or publishes no audio. Before, the state was
    only drawn on tiles without a picture, so the face you were looking at
    never said it could not be heard. The label is redrawn whenever that
    person's status changes.
  * **A tile with no picture says whose it is.** Publishing a microphone earns
    you a tile, but the tile is built for a picture: its label carries the
    protocol username, which is empty for anyone who joined without a name,
    and nothing on it says whether the microphone that earned it is even live.
    An empty box in the middle of the stage was the result. Such tiles now
    carry the same label as the placeholder cells — the display name from the
    people list, and glyphs for what is not being published.
  * **Participants publishing nothing get a tile too.** The grid is built from
    streams, so somebody with neither a camera nor a microphone on had no cell
    in it at all: with your own camera on, the stage was your face at full
    size and no sign that anyone else was in the room. They now take a cell
    that looks like a tile with the picture missing — the same one the empty
    stage draws, in the grid rather than over it — under the same “display
    audio-only users” setting, which is the one that decides whether people
    who are not sending a picture appear on the stage at all. The two
    mechanisms stay disjoint: with *no* picture anywhere the empty stage
    covers everything and draws the people itself, so no cells are built
    underneath it. Not drawn in the 1-on-1 speaker view, where the remote's
    picture is positioned over the whole stage — speaker views are about
    pictures, and the participant list is what lists the room.
  * **The same choice while you are alone.** The toggle used to appear only
    once a second person was publishing, so the layout of the room you had
    just opened could not be arranged until somebody arrived. With your camera
    on and nobody else publishing, it now switches between your picture
    filling the stage and your picture stepping into the corner as the
    thumbnail — leaving the stage to say who is in the room: **“You are the
    only one here”**, or a tile per person if others are present with their
    cameras off. That note replaces the placeholder tiles whenever you are the
    room's only participant; a tile carrying your own name told you nothing.
    (The empty stage is computed from what is *behind* the thumbnail, not from
    whether any camera is live: in a speaker view your own picture has left
    the stage for the corner. A tile that is not being rendered does not count
    either, so hiding your own view with the eye brings the placeholder up
    instead of leaving a black field.) Wherever the stage is idle *and* the
    thumbnail floats over it — including a 1-on-1 whose other side has no
    camera — the call area is lifted over the placeholder and hidden by
    visibility, with the thumbnail alone turning it back on: it has a picture,
    and it is the one thing there the pointer still has to reach. The lift is
    on `#video-container` rather than on the grid inside it, and that is a
    cross-engine trap worth remembering: below 1025px the container is
    `position: fixed`, and **Firefox establishes a stacking context for a
    fixed element where Chromium does not**, so a `z-index` on the grid was
    sealed inside it and the placeholder — a sibling of the container — was
    painted over the thumbnail. Firefox only, narrow windows only, and only
    with somebody else in the call whose camera was off.
  * **Picture format and auto-framing** (`static/framing.js`). The settings
    offer a **picture format** — as the camera gives it, 16:9, 4:3, 1:1, 3:4
    or 9:16 — and the camera is cut to it *before* it is encoded: the server
    forwards one encoding to everybody, and with end-to-end encryption cannot
    see it, so only the sender can make the picture another shape, and what it
    cuts no receiver gets back. The cut is drawn by the same canvas pass that
    turns a phone's picture upright (`cameraGeometryFilter`, which replaces
    the orientation-only filter): one `drawImage`, read from the settings
    every frame, so going from one format to another takes effect on the next
    frame without publishing again. It is placed around where a face sits in
    a webcam picture — centred across, a little above the middle — so a cut
    at the top and bottom takes more from the chest than from the forehead.
    Blackboard mode never cuts. On the receiving side, the **auto-framing**
    switch extends the 1-on-1 speaker view's fill-or-fit to every tile in
    every view: a picture fills its box when that costs at most 40% of its
    width at the sides or a quarter of its height, the latter weighted the
    same way (the old rule never cut the top or bottom, because a centred cut
    took the forehead with the chin); otherwise it is shown whole. With the
    switch off nothing is cut, and a shared screen never is. Your own
    thumbnail takes the shape of what you send, narrower when it stands up —
    a fixed 4:3 box cut a 9:16 picture to a strip. Picking “none” as the
    filter no longer leaves a phone's picture sideways until the camera is
    reopened: the canvas the camera needs is worked out in one place
    (`cameraFilterFor`) on every change. While the picture can be cut — a
    format picked, or fitting to the other screen on — the camera is opened
    at **1280×960** instead of the default 640×480, so every format keeps
    960 lines: 9:16 out of 640×480 was 270×480, a blur on a laptop's screen.
    The same 4:3 shape on purpose: a phone's sensor is 4:3, and its 16:9
    modes cut the long side of it, which on a phone held upright is left and
    right — asked for 1280×720 it sent a picture narrower than the room.
    The running camera is asked for the new size (`applyConstraints`) and
    is **never closed for it** — nor for the rotation buttons, auto-rotate
    or a filter, which only decide the canvas: closing and reopening it
    made Firefox on Windows refuse the camera ("Failed to allocate
    videosource") until the page was reloaded.
    The bitrate ceiling counts 1280×960 and what is cut from it with 720p
    (4 Mbit/s), not with 1080p's 6, and **a phone's camera never sends more
    than 2.5 Mbit/s**, held by the phone itself: at 3.5–4 Mbit/s a phone lost
    4–35% of its packets over home Wi-Fi three times in an hour. A filter
    picked by hand takes the canvas instead: the format is greyed with a
    note, and the camera is not asked for more for a cut that cannot
    happen. The format list sits under the fitting switch and is greyed,
    label and all, whenever it does not apply.
    **A phone turned on its side stays upright.** Chrome and Firefox on
    Android already turn the camera's frames to the screen; the canvas
    added the screen's angle on top and laid the picture on its side until
    the arrows were pressed. It now draws only the fixed base rotation.
  * **Fit the video to the other person's screen** (a switch under the
    format). In a one-to-one call there is one person to send to, so the
    sender can pick the format for their screen: every receiver reports the
    shape of the box it shows each camera picture in (a `sozvon-view` user
    message, sent when a picture arrives and after each relayout — the
    stage in the speaker view, the column width and row cap in the grid,
    never the picture's own element, which takes the picture's shape), and
    the sender cuts to the nearest format: a laptop seen on an upright phone
    goes out as 9:16, an upright phone seen on a laptop as 16:9. The latter
    keeps under half the phone's height, but the cut is weighted towards the
    chest, and on a real phone the face was all there — a first version
    stopped such a picture at 1:1, which left wide bars for nothing.
    The choice only changes when another format fits clearly better, since
    each change resizes the encoder; what remains, the receiver's
    auto-framing fills. One-to-one counts people, not sessions: sessions
    under one name are one person, whose latest report counts, and our own
    other sessions are us — a session the other person left behind in
    another app's browser no longer turns the call into one of three. With a
    third person the format picked by hand applies again; the drawer says which format is being sent and greys the
    list while it is overridden. Older clients send no reports, and nothing
    is adapted to them. The shape crosses the server in clear, even in an
    encrypted room. Next: a face detector instead of the fixed point of
    interest.
  * The **“show self-view” pill** is offset by the open settings drawer. It is
    fixed to the viewport, so when the drawer pushed the call area aside the
    pill stayed against the window edge — underneath the drawer, which left
    the only control that brings the self-view back unreachable until the
    drawer was closed.

### People & chat

  * **Unified people + chat panel** — a single resizable split replaces the
    separate lists, with **unread** and **knock** (waiting-room) indicators.
    It **stays where you left it across a change of layout**: the `active`
    class means “collapsed” on the desktop layout and “open” on the mobile
    overlay, one class with opposite meanings, so crossing the 1024px
    breakpoint silently reversed it — a panel the user had closed sprang open
    by itself the moment the window was narrowed, and closed itself again on
    the way back. The panel is toggled at the crossing, which restates the
    same visible state in the new layout's vocabulary.
  * The **panel toggle** is redrawn — the chat bubble is tucked into the
    bottom-right corner of the person icon (with a halo so the two glyphs read
    as person + chat), and the unread/knock dot moved to the top-right, clear
    of it. On desktop the button is **pinned**: opening the panel no longer
    shoves it sideways, so it closes from the same spot, like the settings
    button. The **room title** moved out of the top bar into the panel header so
    the pinned button can't overlap it. The **E2EE lock + emoji SAS** stays in
    the top bar, offset just clear of the toggle (and sliding with the panel as
    it opens), so it is always visible with room for the emoji.
  * **No lines where spacing will do.** The panel used to be drawn with rules:
    one down its full height, one under the room title, one under every
    participant, one over the composer, and a box around the send button. On a
    screen whose content is a handful of faces, a full-height hairline is the
    longest mark there is. They are gone — the column is set off by its fill
    plus `--panel-edge` (a soft shadow in the light theme, nothing in the dark
    one, where the `--surface` step over true black already does it), the rows
    by their avatars and their spacing, the composer by its filled field. The
    split between the list and the chat keeps its drag handle, but the handle
    only draws itself under the pointer, when the resize cursor appears.
    **The settings drawer is the same object and now takes the same edge.** It
    had kept `--shadow-2`, a drop shadow offset *downwards*: on something as
    tall as the window that falls off the bottom of the screen and spreads
    sideways instead, darkening the stage along the drawer's edge — so beside a
    panel casting nothing (dark) or a thin directional edge (light), the drawer
    read as sitting on slightly different ground, though both fills are the
    same `--surface`. `--panel-edge` gained a mirrored twin and each column now
    casts away from itself, into the stage. `--shadow-2` returns below 1025px,
    where the drawer stops pushing the call aside and covers it: there it
    genuinely floats, and a floating thing casts a floating thing's shadow.
    **Mic and camera state left the list** at the same time: it is printed on
    the person's tile, beside their face, and a second copy at the end of
    every row put an icon on every line to say what the tile already said. The
    raised hand stays — it is a request, not a state. The **room title** drops
    to medium weight: at 700 the one word everybody in the room already knows
    was the boldest text on the screen.
  * **The alert dot says what is still outstanding.** It was set and cleared
    by hand, and the only thing that cleared it was opening the panel. So
    admitting a knocker straight from the toast — which is the entire point of
    the toast carrying an Admit button — left the dot pulsing about somebody
    who was already in the room, and the only way to stop it was to open and
    close the panel you had just been spared. It is derived now, from the two
    conditions it stands for: a chat message that has not been on screen, and
    a lobby row still waiting. Whichever of them ends takes the dot with it,
    and a knock still unanswered keeps it after the panel has been read.
    Pending knocks are also **dropped on disconnect** — the server never
    withdraws them, so a hang-up used to leave a knocker as a row and a live
    Admit button for a room you had left.
  * **Ephemeral 1-on-1 chat**: when the other party leaves a two-person call
    the chat is wiped. An operator also clears the **server-side history**, so
    a private conversation is not replayed to whoever joins next; a non-operator
    clears their own view. Larger meetings (more than two participants) are left
    untouched.

### Controls & media

  * **The dock is glass.** The floating pill was outlined *and* lifted by a
    shadow; the shadow is what makes it read as floating, so the outline went
    and the veil thinned to `--dock-bg` (a light film in either theme — the
    light one cannot use a black veil, because the dock also floats over
    other people's video and its dark glyphs have to survive a dark frame).
    The blur behind it goes up to compensate. The buttons inside were
    flattened earlier for the same reason; the leave button's red ring is now
    the only ring in the dock, which is what a warning should be — and the
    hairline that used to stand before it is replaced by 6px of extra gap,
    which says "and then, separately, this one" without drawing anything.
  * **Independent camera and microphone** buttons — toggling one no longer
    affects the other.
  * **A microphone that drops out mid-call comes back on its own**
    (`static/mic-recovery.js`). Upstream closes the whole camera stream when
    any of its tracks ends, so a headset re-pairing or a driver reset took
    the picture away along with the sound, and nothing returned until the
    user pressed the microphone button. Now the stream stays up, the
    microphone is reopened (five attempts over ~10 s, preferring the chosen
    device and falling back to the default one), and the new track is
    swapped in with `replaceTrack()`: the same connections throughout, no
    renegotiation, E2EE untouched. If it cannot be reopened the call goes on
    with video alone and the microphone button shows "off". Screen sharing
    still ends with its track, which there means "stop sharing".
  * **A refused camera or microphone says why and what to do**
    (`static/media-help.js`). It used to be a four-second toast, "access was
    denied". Now a card stays at the top, in the call and in the pre-join
    device check, until it is closed or the device opens, with steps chosen
    from the Permissions API state and the platform: a site blocked in the
    browser settings, a prompt that was dismissed or never shown, or a site
    that is allowed while the system refuses the browser. On Android the
    second case names the cause nobody guesses: Chrome will not show a
    permission prompt while another app draws over it (a chat bubble, a small
    video window, a screen filter) and says only "This site can't ask for
    permission". Allowing the site while the card is up retries on its own.
  * **A change to the sound never reopens the camera.** Upstream publishes
    the camera stream anew for any change of media, closing the camera and
    opening it again; turning the microphone on mid-call is added to the
    stream in place, but when that cannot be done, and for a change of
    microphone or of the audio settings, the stream was still republished
    that way. A gap in the picture at best: on 2026-10-14 a guest's camera
    came back white and stayed white. Now the running camera track is carried
    over to the new stream and only the microphone is opened; a microphone
    that cannot be added in place falls back to this instead of failing.
  * **The microphone you pick is the one that opens.** A device id passed to
    `getUserMedia` as a plain value is only a preference, and Chrome opens
    the default microphone over it; the picker then went back to the
    default, so choosing another microphone did nothing (a guest on
    2026-11-06 tried several times). Chosen cameras and microphones are now
    asked for exactly (`getChosenMedia`), in the call and in the device
    check; one that is no longer there gives the default device and a
    message saying so.
  * **Quick changes of devices raise no errors.** The server's answer,
    renegotiation request or abort for a stream the client has just closed
    or replaced is let go instead of thrown as "unknown up stream"
    (`protocol.js` remembers the closed ids); a message about an id the
    client never published still is an error.
  * **Two replacements in a row leave no frozen picture behind.** A new up
    stream names the stream it replaces in its offer, and the server closes
    that one — but a stream replaced again before its own offer went out was
    never known to the server, so naming it closed nothing, and the stream
    *it* was replacing went on being forwarded: everyone saw a second, frozen
    picture of the same person. `newUpStream` now passes on what an unsent
    stream was replacing. Found when a third person joined a call: simulcast
    turning on and fitting the picture to one screen turning off replaced the
    camera twice at once. An upstream bug too.
  * **State-reflecting mic/camera icons**: each colours by what is live right
    now — **blue + upright** when the device is on, **red + slashed** when off.
    The old neutral-grey in-between state is gone.
  * **Camera control** as a camera-icon toggle (`fa-video-slash` / `fa-video`),
    consistent with the mic and share icons. Still `<button>` elements, so the
    underlying present/unpresent logic is unchanged.
  * The in-call **Sozvon brand** moved out of the people-panel header into the
    settings drawer, freeing the panel top for the participant list.
  * **Clean login / waiting-room screen**: a `pre-join` body class (from
    `reflectPreJoin()`) hides the top bar, participant sidebar and chat on the
    authentication and waiting-room screens; they return once joined.
  * **Media defaults**: high-quality audio and unlimited send bitrate by default.
  * **Fullscreen from inside the call**: a dock button that does what F11 does,
    for the people who are in a call rather than at a keyboard with a function
    row. Its icon and tooltip describe what a click will do. Shown only where
    the Fullscreen API can take the page (iOS Safari only ever offers it for a
    `<video>`, so there the button is absent rather than dead), and only on the
    desktop layout — an eighth circle does not fit the dock on a phone, whose
    browser has no F11 to stand in for anyway. The glyph is **drawn in CSS**,
    not taken from Font Awesome: the vendored webfonts are subset to the icons
    already in use, and a new `fa-` class renders as nothing, silently, until
    `contrib/subset-fontawesome.py` is re-run.
  * **Call duration**, in a small pill at the top centre — the one strip
    nothing else claims. It counts from the moment a **second person joined**,
    not from when you did: an operator who opens the room twenty minutes early
    is not in a twenty-minute call. A peer dropping and coming straight back
    (a phone changing network, a reload, our own reconnect) keeps the same
    clock; only two minutes alone in the room end it. It is a setting, and the
    default follows the role — **on for the host**, who is running a session
    and needs to know how far into it they are, **off for the guest**, who did
    not ask for a stopwatch on their conversation but gets the switch. Touching
    the switch pins it either way.
    It is printed over the video, so it wears the on-video pair — white
    digits on a 60% black backing — rather than theme text on the dock's
    near-transparent fill, which vanished over a bright picture.
  * **Auto-hiding call chrome**: the top bar and bottom control dock slide away
    after 3 seconds of inactivity so the video fills the screen, and return on
    any pointer move, tap, key press or scroll. Paused wherever it would get in
    the way — the login/waiting-room screen, an open people+chat panel, or a
    focused input field.
  * **Call quality you can see.** Upstream said nothing while a call
    degraded, and when ICE finally failed, only `Cannot receive media from
    user X, still trying...` — in English, with no hint of the cause or the
    remedy. Every stream is now polled with `getStats()` every two seconds
    (its own timer, so it works with activity detection off, and
    `protocol.js` is untouched) and graded by `static/connection-quality.js`
    — packet loss, round trip and jitter — as good, weak, poor or lost.
    Levels get worse after two polls and better after three, so a blip says
    nothing and a recovering link does not flap. While a link is not good its
    tile carries a signal-bars pill with the words ("Poor connection"), and a
    translated toast names the person and the likely effect: "Лена: связь
    плохая — звук и видео могут прерываться", then "связь восстановилась"
    once it clears. Your own uplink gets its own advice ("try turning off
    your camera"), and when every remote link degrades at once the client
    says the problem is probably on your side instead of blaming each person
    in turn. The same toast is not repeated within 30 s unless things get
    worse. Prompted by a live call on 2026-09-16 where both servers were
    healthy, the path was not, and nobody in the call could tell.
  * **Video that shrinks when the link cannot carry it.** The SFU already
    caps a sender from its receivers' packet loss and REMB, but our TURN
    relay runs over TCP only: nothing is ever lost, and delay arrives in
    bursts the delay-based estimator does not read as congestion. With the
    send default at `unlimited`, a sender pushed 4–6 Mbit/s for an hour on
    2026-09-17 and the other side heard audio drifting behind the picture.
    Now each receiver judges its own playback (`static/bitrate-control.js`):
    audio jitter-buffer delay, video freezes, concealed audio. A stream that
    lags for two polls gets a `sozvon-bitrate` user message asking its sender
    to cap that stream at 0.6× what was arriving (at most every 6 s, never
    below 150 kbit/s). After ~16 s of clean playback the cap opens by 1.3×,
    or 2× when the sender is not even using it, and above 3 Mbit/s it is
    lifted: on a good link the call runs at full quality, as before. The
    sender applies the tightest fresh request on top of its own setting and
    forgets one that has not been refreshed for 35 s. Requests are ignored
    while sending simulcast, where the SFU already gives a weak receiver the
    low layer.
    A receiver lifts its request as soon as it stops receiving the video
    (stream closed, or no inbound video), and the sender drops every
    request of someone who leaves; it accepts requests only from people in
    the group and only as finite numbers, clamped to 150 kbit/s-100 Mbit/s.
    The sender cannot check that the requester actually receives the
    stream, but the SFU can (`rtpconn/bitrateask.go`): a request that
    tightens a cap is relayed only to the stream's owner, and only while the
    requester is subscribed to that stream; lifting needs no such proof.
    Before this, anyone with the `message` permission could unsubscribe from
    everything and still hold someone's video at the floor for every viewer.
    What remains is a subscriber who lies about its playback: that is
    bounded, not prevented -- at worst the 150 kbit/s floor.
    **The path's own delay is not the sender's.** A path that delivers in
    bursts (the TCP relay, a VPN, a mobile network) keeps the audio buffer
    at 250–350 ms whatever the sender sends. Judged against the fixed
    thresholds alone, such a call looked congested for good: on 2026-10-09
    and twice on 2026-10-12 the cap fell to the 150 kbit/s floor within a
    minute and stayed there to the end of the call, an hour in one of them.
    So the receiver remembers the delay it saw at lower caps: whatever the
    buffer held even at a cap 30% or more below the current one, or at the
    floor, is the path's. Congested and healthy are then measured from that
    (sender's share: 150 / 50 ms of audio, 200 / 80 ms of video), never
    tighter than the fixed thresholds. The path's delay is kept while it
    still explains what the buffer shows, and lowered when the path is seen
    to improve; with no such evidence, as at the start of a stream, the fixed
    thresholds apply alone. Each request in the connection log now carries
    it too (`path audio 280ms path video 50ms`).
    **A camera rises to a ceiling, not past it.** Lifted entirely, a
    sender's browser pushed a camera to 7–10 Mbit/s on 2026-10-13; within
    minutes the receiver lost 15–44% of the audio in an interval or heard it
    300 ms late, the cap came down and was lifted again -- 26 times in an hour,
    14 audible breaks. A camera captures about 640×480 by default, which
    looks its best at 1–1.5 Mbit/s, so a camera stream (by its label) now
    stops at a ceiling set by the largest picture it has shown: 2.5 Mbit/s up
    to 540 lines, 4 Mbit/s up to 800, 6 Mbit/s above (1080p, the blackboard
    mode). Lines are the picture's short side, so a phone held upright
    (480×640) gets the 640×480 ceiling, not 720p's: on 2026-10-14 its 4 Mbit/s
    was more than a mobile uplink carried, and the cap climbed into it and
    broke the audio seven times in an hour. A shared screen or a video file is lifted as before. Every two
    minutes the receiver also logs the picture each stream delivered
    (`receives 640x480 at 30 fps (worst 24), 2412 kbit/s, cap 2500 kbit/s`),
    so a call can be checked afterwards for what a cap did to it.
    **Each delay is logged with what it is made of.** On 2026-10-14 a call
    held its audio about 300 ms behind on a clean network (15–30 ms of
    arrival jitter, no loss), and cutting the video to the floor did not
    shorten it, so the delay was not the sender's -- but nothing in the log
    said whose it was. Requests and the two-minute picture reports now carry
    the jitter buffers' target and minimum delay next to each delay
    (`audio delay 300ms … audio target 290ms audio minimum 40ms`). The
    minimum is the target with constraints from outside the buffer taken
    away -- mainly audio/video synchronisation, also a playout hint -- so it
    shows what the arrival jitter alone would need; delay minus target is a
    backlog not yet played out. Target minus minimum is the outside share
    only roughly: the buffer's own ceiling holds the target down and not the
    minimum, so on a very uneven path the minimum can exceed the target.
    Requests also log the video decoding time alone (`decode 2ms`): the
    `processing` figure runs from a frame's first packet, so it includes the
    jitter buffer and cannot show a receiver too busy to decode. A figure
    the browser does not report is left out, never logged as zero, and the
    new figures come at the end of a request's line so that the earlier
    ones keep their places. Only reported; nothing is decided on them yet.
    **A published camera says how far its picture got.** On 2026-10-21 a
    guest turned her camera on nine times and not one video packet left her
    browser, her own preview empty as well, while the same camera worked in
    another service; the log could only say that nothing arrived. Six
    seconds after a camera stream is published the client now reports each
    step between the camera and the wire with its own count
    (`static/camera-diag.js`): the camera track (live or ended, muted, size,
    frames delivered where the browser counts them), and on touch devices
    or with a filter the hidden element feeding the canvas (paused or
    playing, what its `play()` came to -- a refusal was never caught before
    -- and frames drawn), then the frames the sender took in, encoded and
    sent as packets, and the frames the preview showed. The first zero is
    where the picture stops:
    `camera after 6s: ios/safari touch; track live; canvas orientation,
    element paused ready 0 0x0, play NotAllowedError, drawn 0; sender got 0
    frames, encoded 0, sent 0 packets; preview 0 frames`. The platform goes
    out as a family of words (`android/chrome`, `ios/safari`, `app desktop`),
    never the user agent; a count the browser does not report is left out.
  * **A phone that puts the call in the background says so**
    (`static/away.js`). Measured on a real phone on 2026-10-23 (Android 16,
    Chrome 155): within a second of the home button or the screen going
    off, the system closes the camera and silences the microphone, though
    the page's tracks still read "live"; a minute later the browser loses
    the network, and two minutes after hiding the server ends the session.
    Nobody else was told: they kept a still picture and silence. Now a
    phone or tablet (touch points and a coarse pointer -- a computer keeps
    its camera running when hidden, so it never marks itself) sets
    `away` in its per-user data when the page is hidden, as the raised hand
    does; the others see "In another app -- camera and microphone paused"
    over a dimmed picture, and a crossed-out camera in the people list. A call the
    background interrupted is rejoined on return with a message saying so
    rather than a bare "reconnected". While a phone's page is hidden its
    paths are not judged by the UDP fallback either: the phone takes the
    network away from a page in the background, and on the real phone that
    made the call give up UDP for six hours.
    **The orientation canvas draws only new camera frames.** It used to be
    drawn on every tick, so a stopped camera went on sending its last
    picture at thirty frames a second -- a still face that looked live, with
    the receiver's freeze counter at zero. It now draws when the element has
    a frame it has not drawn (`getVideoPlaybackQuality()`, or
    `requestVideoFrameCallback` where Firefox reports no count).
    **The canvas keeps its frame rate in the background.** With the picture
    format a computer's camera goes through it too, and a computer, unlike a
    phone, keeps its camera running when the call is behind another window:
    there Firefox held the canvas's timer to one tick a second, and the
    frame check (requestVideoFrameCallback, which runs with the page's
    rendering) to one frame a second, so the other side got a frame a second
    with freezes, and the bitrate controller cut the stream to its floor
    (measured on 2026-11-09, Firefox 159). The ticks now come from a worker
    (`filter-tick.js`), whose timers are not held back, and a hidden page on
    a computer draws on every tick at the camera's rate; a phone keeps the
    check, since its camera stops in the background. Drawn blind, it draws at
    the rate the camera was measured giving while the page was visible,
    which can be well under the rate it reports. Where the worker cannot
    start or its script does not load, the page's own timer takes over. The
    clock also runs at twice the camera's rate when visible: at the same
    rate it drifted against the camera and lost one frame in five.
    Two server fixes found on the way: **changes of a member's data reach
    the room in the order they were made** (each `setdata` was pushed from a
    goroutine of its own, so `{"muted": null}` then `{"away": true}` could
    arrive reversed and leave the room with the older), and **a
    `requestStream` for a stream that is gone no longer ends the session**
    (a stream closed while the request was in flight killed a session a few
    hundred milliseconds into a rejoin).

### Localisation

  * **Russian / English** via a small framework-free engine (`static/i18n.js`):
    markup tagged with `data-i18n*` is translated, and `Sozvon.i18n.t(key, params)`
    covers dynamic strings. Language is auto-detected, remembered in
    `localStorage`, and switchable via EN/RU toggles on the login card, settings
    drawer and landing page. Operator pages (stats, change-password) and
    server-originated messages are still English.
  * **The 404 page is translated too**, and carries no toggle of its own — the
    remembered preference and the browser's language are enough for a page you
    arrive at by accident. `data-i18n` on `<title>` works as it does anywhere
    else, so the tab reads in the visitor's language as well.

### Deployment theming hook

  * A deployment can reskin its instance **without patching the tree**: the
    visitor-facing pages (landing, login / waiting room, 404) load
    `static/theme/theme.css` last (so its rules win the cascade) and
    `static/theme/theme.js` right after `i18n.js`. In the stock distribution
    both are documented no-op stubs, so Sozvon looks and reads the same as
    always; a deployment replaces the contents of `static/theme/` at deploy
    time.
  * `Sozvon.i18n.override(tables)` merges per-language string overrides over
    the built-in translations and re-translates the page, letting a theme
    reword any `data-i18n` key (including dynamic strings that go through
    `Sozvon.i18n.t()`); branding swaps (logo, wordmark, title) are plain DOM
    work from `theme.js`.
  * Theme assets (fonts, textures, SVG) live in the same directory and are
    referenced by relative URL — the same-origin CSP applies to them as to
    everything else. Site-specific themes are intentionally **not** part of
    this repository, in line with keeping deployment-specific setup out of
    the tree.

### Lobby / waiting room

  * Guests join a group via a normal link, enter only a display name, and are
    placed in a waiting room instead of joining directly.
  * The operator sees each pending request and admits or denies it.
  * A `lobby` group is **always** gated while an operator is present: guests
    wait regardless of the group's lock state, so the room behaves as a private
    room across server restarts without relying on `autolock`. (If no operator
    is online yet, the guest is asked to come back.)
  * Invite tokens bypass the lobby (the token itself is the pass).
  * **A full room refuses the knock at the door.** The seat limits —
    `max-clients`, the operator's runtime 1-on-1 lock, and the two-participant
    cap of `require-e2ee` — are checked before a knock is taken, not only on
    the join after admission. Upstream Galène has no lobby, so it never had to
    order the two; here the knock used to be accepted whatever the room's state,
    the operator admitted it, and the guest was then turned away with an English
    "too many users". The refusal now carries a machine code (`group-full`,
    `group-one-on-one`, `group-e2ee-full`) that the client turns into one of
    three localised sentences — the third is not "the room is full", since only
    two are inside. Nothing about who or how many are inside reaches the
    doorstep. Operators present in the room get a **silent** notice that
    someone was turned away (no sound: there is nothing to act on), so they
    know it is time to free a seat or raise the limit. The same codes cover an
    admitted guest who finds the room filled up while they waited.

### Operator room

  * A group marked `"operator-room": true` becomes an **operator hub**. When an
    operator logs in they land on a **dashboard** instead of the call UI (and no
    camera/microphone is requested). The hub is also served at the **site root**
    `/` (the landing page is skipped when a hub exists), so the operator just
    opens the site and logs in; a guest has no hub credentials and cannot get in
    there, and reaches a call only through a personal token link.
  * From the dashboard the operator **creates a personal invite link per
    client** — each link is a stateful token scoped to its own child room
    `hub/<slug>`, with an optional forced client name and a chosen validity
    (**perpetual by default**, or 1/7/30/90 days). A perpetual link carries no
    expiry; unlike upstream — which required every stateful token to expire and
    treated a missing expiry as *invalid* — a nil expiry now means *never
    expires* (the token-list sort and the expired-token cleanup already treated
    it that way). The label may also be left blank: a random slug is generated.
    The link uses a **short root form** `/<slug>/?token=…`
    (the server maps it back to `hub/<slug>`), so the guest never sees the
    `/group/<hub>/` prefix; the long form keeps working. A real static file or
    directory of the same name still takes precedence. Links can be copied, extended and **deleted** (a real
    delete, over the operator's own WebSocket — upstream only offered expiry).
  * Each link shows a live **status** — *idle* / *knocking* / *in call* (with
    who is connected) — refreshed by polling, with the knock sound and a toast
    when a client newly knocks. **Join** opens the client's room; **the red
    hang-up button there returns the operator to the dashboard.**
  * **Knock-and-approve for links.** Unlike an ordinary invite token (which
    bypasses the lobby), a client opening a personal link still **knocks** and
    waits until the operator admits them — *even when no operator is in that room
    yet* (the room is held open, not refused). The token only decides *who may
    knock*; a room with no token cannot be knocked on at all (closing any
    inherited `wildcard-user`).
  * Child rooms are ordinary auto-subgroups of the hub, forced into the lobby at
    runtime (the hub's own config is never rewritten). They inherit the hub's
    codecs, keys and `e2ee`, so a per-client call can be end-to-end encrypted.
  * The operator navigates hub → room → hub without re-entering a password via a
    short-lived (12 h) hierarchical **session token** kept per browser tab.
  * **A link says that it is one.** The dashboard used to decide what to list by
    the only thing it could see — the token's group: anything belonging to a
    child room was drawn as a client's link. But a child room's group also
    collects tokens minted *inside* it: a "remember me on this device" the
    operator ticked while logging in there, an `/invite` from the room's menu.
    Those appeared as extra cards on the same room, so one client showed up as
    three links — and the remembered one, minted with the operator's own
    permissions, was a card you could copy and send, handing a client the room
    as an operator. The mint now records what it made: the server sets `link`
    on a token exactly when a hub mints it for one of its child rooms, which is
    the only shape a client link has, and never reads the field from the client
    request, so a token cannot claim to be one. The dashboard lists tokens
    carrying it; for tokens minted before the flag existed it falls back to the
    old guess minus what a client link can never be — an invite that grants
    `op`. "Remember me" is not offered in a child room at all (it belongs to
    the hub, which is where the operator logs in), and re-logging in now
    **revokes the token it replaces** rather than leaving another live one
    behind — as does logging out, which used to forget the device locally while
    the token stayed valid for its full 30 days.
  * **The dashboard is headed "Operator panel"**, not the hub's `displayName`.
    It had been showing the room's name ("Reception"), which named the thing
    the operator was standing in rather than the page they were looking at, and
    told them nothing they did not know. The hub name keeps the one place it
    still earns: the browser tab, which is where you tell two of them apart on
    a server carrying more than one operator group (only the first is served at
    `/`). Note the same `displayName` is inherited by every child room, so a
    client opening their personal link sees the hub's name as their room's —
    deliberate as far as the client is concerned (it says whose practice they
    have reached), and worth knowing about when naming a hub.
  * **Nine frames became one.** The dashboard had a card drawn round the page,
    a rule under each of two sections, a box round every link, a pill round
    every status, an outline round the URL and one round each of four buttons —
    most of them boundaries the content already had. The card went for the same
    reason the join screen's did: nothing sits behind it. The rules went the way
    the drawer's did, replaced by the same caps micro-header and the space
    around it; the list gained one of its own, so the page reads as three named
    sections rather than two lines and a remainder. The one frame kept is the
    one doing work — a link is a discrete object in a list, so it keeps a fill,
    and only a fill. **Status wears a shape only when the status is news**:
    *idle* is what a room almost always is, and a pill round it put a frame on
    every row to report the absence of anything; *knocking* and *in call* keep
    the pill and the colour. Copy and Delete lost their outlines and let hover
    do the work, leaving one drawn button per row — the one you came for. Name
    and expiry now share the first line, so a link costs three lines instead of
    four. And the join screen's glow stopped leaking: it hung off
    `body.pre-join .btn-blue`, which the dashboard also sets, so every Join in
    the list and the Create above it wore a halo that is supposed to mean *the
    one thing to do here*.
  * **A server installed by `contrib/install.sh` gets a hub by default**, so the
    person who deployed it lands where rooms and links are made rather than in a
    call of their own. The group the installer creates carries
    `"operator-room": true` and neither a `wildcard-user` nor a public listing:
    the only way in for anyone else is a link the operator hands them.
    `--operator-room no` restores the previous shape, an ordinary room behind a
    waiting room that anyone knowing its address may knock on. On an upgrade the
    existing group file is read back rather than overwritten, so what the
    installer reports matches the group that is actually there. The result it
    writes for a client to read gains `"hub": true|false`, and its `url` is the
    site root when there is a hub; the clients open that address after a deploy
    (the Android app already opened the origin; the Electron launcher now takes
    an empty room as "open the server itself").
  * **The operator changes their own password on the panel**
    (`static/password-change.js`, an "Account" section under the link form).
    Upstream already has the server side: the `.users/<user>/.password` API
    takes the user's own current password, re-hashes the new one with bcrypt
    and rewrites the group file. It offers that as a bare page in a new tab,
    behind a small link in the settings drawer that the operator panel does
    not show. The panel now has the form in place: current password, new one
    twice, refused before sending when the two differ, when it is shorter
    than 8 characters or longer than bcrypt's 72 bytes, or when it is the
    current one. Credentials go out as UTF-8 (`btoa` alone throws on
    Cyrillic). The section only appears where the server may rewrite group
    files, which needs `"writableGroups": true` in `data/config.json`, so
    an operator is never offered a form that can only fail. The other
    groups that define the same user are left alone: a password is per
    group, and changing it here changes it for this hub and its rooms.

  Sample hub configuration (`groups/<hub>.json`):

  ```json
  {
    "displayName": "Reception",
    "operator-room": true,
    "users": { "operator": { "password": "…", "permissions": "op" } }
  }
  ```

  (No `wildcard-user`, no `public`. Child rooms `<hub>/<slug>` are created on
  demand as clients knock, and disappear once empty.)

### End-to-end encryption (per group)

  * Opt-in per group via `"e2ee": true` in the group config. When set, the web
    client encrypts media **in the browser** with a key the server never sees,
    so the SFU only ever forwards ciphertext.
  * Two participants run an ephemeral **ECDH** key agreement over the signalling
    channel, authenticated **ZRTP-style** by a 5-emoji Short Authentication
    String the two humans compare aloud; a man-in-the-middle (including a
    malicious server) yields a different SAS on each leg. The responder commits
    to its key first, so the SAS cannot be ground to match.
  * Per-sender **AES-256-GCM** on each encoded frame via `RTCRtpScriptTransform`
    (`static/e2ee-crypto.js`, `e2ee-worker.js`, `e2ee.js`). The SFU stays
    untouched: the frame keeps a cleartext codec prefix (VP8 keyframe = 10 bytes,
    delta = 1; Opus = 0) so `codecs.go` still parses keyframes; the prefix is
    authenticated as GCM additional data and a per-transform IV salt prevents
    nonce reuse across stream replacements.
  * Server side mirrors the `lobby` plumbing: an `E2EE` field on the group
    description and on `Status` (`group/description.go`, `group/group.go`)
    advertises the mode to clients.
  * Scope: exactly two participants, VP8 video + Opus audio (forces VP8 and
    disables simulcast while on). `static/e2ee-test.html` exercises the
    handshake and emoji SAS standalone.
  * **Honest security indicator, never fail-open.** The controller now runs in
    every browser (even those without `RTCRtpScriptTransform`) so it can report
    the real state: a green closed lock + emoji only when both peers are
    actually encrypting; otherwise a red open lock. A browser that cannot
    encrypt announces this to its peer (`{t:'nocrypto'}`) instead of silently
    publishing cleartext while the peer shows "secure". Three-or-more-party and
    unsupported-peer calls fall back to an explicit *“not encrypted”* state.
  * **Require-encryption option** (`"require-e2ee": true`, only with `e2ee`).
    The server limits such a group to **two participants** (turning away anyone
    who would be the third, `group/group.go`), and clients that cannot encrypt
    **refuse to publish** media and show a full-screen *“unencrypted connections
    are blocked”* notice — so the call can never silently downgrade to
    cleartext. Advertised as `requireE2ee` on `Status`.
  * **Encrypted text chat** in two-party E2EE calls: the message rides the
    (un-stored) user-message channel as AES-256-GCM ciphertext under a chat key
    derived from the same ECDH transcript (`deriveChatKey` in
    `static/e2ee-crypto.js`), so the SFU never sees the text nor keeps it in
    history. Larger or unencrypted calls keep normal cleartext chat.
  * **The handshake holds against the server it is meant to keep out**
    (advisory `GHSA-xvjf-3x6j-9p8h`, fixed in 0.4.2).
    - One commitment and one key per handshake: a repeat is ignored, a
      different one fails it (`failed/commitment`), so the responder's key can
      no longer be swapped after the initiator's is known. The SAS and every
      key are derived from a hash of the whole handshake (both ids, the
      commitment, both keys) under a protocol version; a page of another
      version says so (`failed/version`) instead of showing other emoji.
    - A handshake open for 30 s is marked slow, not failed: signalling resume
      delivers a stalled peer's answer up to two minutes late, and failing it
      left both sides in `failed` until somebody rejoined.
    - A room that has had an encrypted call does not go on in clear without
      the user: a `nocrypto` from the peer or a third participant now blocks
      the call with a *“Continue without encryption”* button (no button with
      `require-e2ee`), and a join whose status turns `e2ee` off is reported,
      not obeyed. While the call only waits for that consent, media stays
      published: the worker drops whatever it has no key for.
    - Chat has a key per direction and a sequence number, with sender,
      recipient, number and kind authenticated: a message the server sends
      back to its author, replays or reorders does not open, and a gap is
      reported.
  * A `cleartextMode` toggle in the media worker forwards frames unchanged for
    the allowed-but-unencrypted fallback, while the handshake window still drops
    unkeyed frames so secure media is never emitted in clear.
  * **Guests' names stay off the server** (`static/guest-name.js`). In an
    E2EE room a guest joins under a pseudonym the browser makes up
    (`~` and ten random letters); the name they typed goes to the peer only
    over the encrypted chat channel, as a message of kind `name` whose
    plaintext also carries a marker -- the kind travels outside the
    ciphertext, so a name relabelled as chat, or chat as a name, is dropped.
    A pseudonym is never shown: tiles, the user list, chat, file offers,
    knocks and the operator overview show nothing (or "someone") until the
    real name arrives. Operators with a password or a remembered login keep
    their username, which the server needs to let them in. Names live in
    memory only, for the call.
    Links follow suit. In an E2EE operator room a client's room gets a random
    name instead of one derived from the label, and the client's name goes
    after `#` in the link, which browsers never send; label and name are
    kept in the operator page's memory, so after a reload the list shows the
    room names only. The in-call invite does the same, and a guest page fills
    the name in from `#` and clears it from the address. On the server, a
    token minted in an E2EE group may name only one of the group's own users
    (`rtpconn/guestname.go`); a guest's name from an older client is dropped.

### Pre-join device check

  * The login card's old *"Nothing / Microphone / Camera and microphone"*
    radio buttons are replaced with two **icon toggles** (camera and
    microphone), both **off by default**.
  * Turning the camera on shows a **live preview**; turning the microphone on
    shows a **level meter** (accent-gradient bars on a canvas), so both can be
    tested before joining. A **device picker** appears under the preview for
    each toggle.
  * The chosen devices are written to the regular media settings — the
    settings drawer's pickers are refreshed with the real device labels as
    soon as a permission grant reveals them — and the preview streams are
    stopped on join so the devices are free for the call.
  * Camera-without-microphone joins are now possible (upstream only offered
    nothing / mic / mic+camera).
  * **The rotate arrows are on the preview**, the same pair the settings
    drawer has and the same quarter turn (`rotateVideo`), in the corner of the
    picture they turn. A sideways camera is noticed exactly once — while
    looking at yourself before joining — and until now the only cure was
    behind a drawer you cannot open until you have joined. The turn is written
    to the same setting the call reads, so it carries in.
  * The preview is a **fixed 4:3 stage** (the ratio the camera is asked for)
    with the picture *contained* rather than cropped: a check whose job is to
    show what your camera is actually sending should not hide a third of it,
    and a quarter turn has to be readable as a turn. A turn swaps the
    picture's own box inside a stage that stays put, so the card does not jump
    between portrait and landscape while you press an arrow. The preview
    applies only the manual base angle, not the auto-rotation — that one
    follows the device's live orientation, which a login form has nothing to
    say about.
  * The same arrows are on the **operator dashboard's** device check, which is
    the same widget under a second id prefix.

### Sign-in, settings & video polish

  * **“Remember me on this device”** (operators only): on login the client
    mints a **revocable, 30-day stateful token** carrying the operator’s own
    username and permissions (via `maketoken`), and stores the *token* — not
    the password — in `localStorage`. On return it auto-probes and a single
    click signs back in as the same operator, no password; expired or revoked
    tokens fall back to the login form. A small server change
    (`rtpconn/webclient.go`) lets a user mint a token for their **own**
    authenticated username (claiming someone else’s defined username is still
    refused). Ordinary guests are never remembered.
  * **Auto-login can’t strand you**: a remember-token carries — and the server
    enforces — its own username, so the auto-login card keeps the **“Log in as
    operator”** link reachable, and editing the name (or choosing operator
    login) drops the token so the typed name/password are honoured instead of
    silently rejoining as the remembered operator. “Remember me” shows only
    while no working token is present.
  * **Settings drawer decluttered**: the “Settings” heading is replaced by the
    Sozvon lockup; the “Media Options” / “Other Settings” frames are dropped;
    the filter control became **“Video orientation”** with localised options,
    and is now **“Rotate video”: two round arrows, a quarter turn each**, sat
    directly under the camera it turns, since turning a picture is something
    you do while looking at it rather than a number you pick from a list of
    four (the stored setting is still the absolute angle the orientation
    canvas applies). **Which way each arrow turns follows the mirror**: your
    own tile is mirrored unless you turn that off, and a mirror reverses the
    direction a rotation appears to go, so the same change of angle reads
    anticlockwise on your screen and clockwise on everybody else's. The arrow
    promises what *you* see while you press it, which is the only feedback you
    have; “Send” → “Outgoing video quality”, “Receive” → “Media reception”,
    “Activity detection” → “Highlight speaker”; blackboard mode moved to the
    bottom.
  * **Top bar**: the E2EE lock sits closer to the panel toggle, and the empty
    grey pill behind a lone red lock is gone (shown only with the emoji SAS).
  * **Links take the palette's emphasis colour**, with their underline doing
    the work of saying they are links. Most already did; the two on the join
    card — “log in as operator” and “log in with different credentials” —
    carried no rule at all and so were drawn in the browser's default blue,
    the one colour the design does not contain. `:visited` is covered too, or
    Firefox keeps a purple of its own for a followed link.
  * Per-tile **bitrate numbers removed**; the toast close “×” made legible —
    and, later, made monochrome. Toastify writes `&#10006;` (U+2716 HEAVY
    MULTIPLICATION X) into the button; no text font in the stack carries that
    codepoint, so it fell through to Segoe UI Emoji and was painted as a
    colour bitmap — a purple ✖ that `color` cannot touch, because a colour
    font paints its own. The library's glyph is blanked and U+00D7 drawn in
    its place: every text font has it, no platform has an emoji for it.
  * **Mobile video controls** overlay translucently and reveal on tap (auto-
    hiding) instead of cropping the picture with a reserved bottom strip. On the
    mobile layout the floating chat button is hidden while the people+chat panel
    overlays the video, so it no longer peeks out beside the open panel.

### Android app & APK self-distribution

  * `android/` holds a minimal **Android app** (Kotlin): a WebView shell
    around the web client plus the plumbing a browser would provide —
    camera/microphone permission handling for getUserMedia, the screen kept
    awake during calls, file downloads, a dark Sozvon theme and icon. The
    server address is asked once and remembered; a **"Change server"**
    launcher shortcut brings the address screen back. Rotation does not
    reload the page (an ongoing call survives it).
  * A GitHub Actions workflow (`.github/workflows/android-apk.yml`) builds
    the APK; no app store involved. See `android/README.md`.
  * **The APK is a release asset** (`.github/workflows/release.yml`): every
    tagged release builds it from the very archives it is about to publish
    (`-PsozvonServerDir`, so the app carries the server version it shipped
    with), signs it with the stable key from the repository's secrets, and
    refuses to publish it unless `apksigner` confirms the signature. The
    fixed asset name makes `releases/latest/download/sozvon.apk` a permanent
    link, which is also what the GitHub-release app stores (Obtainium, Komi
    Store) follow. The version code is derived from the tag so an install
    upgrades in place.
  * `contrib/install.sh` downloads that APK into the server's `data/`
    directory (`--apk no` to skip it), so a freshly installed server offers
    the app at `/sozvon.apk` without the operator having to build one.
  * The server serves `data/sozvon.apk` at **`/sozvon.apk`** when the file is
    present (`webserver`), and the login card shows a **"Download the
    Android app (APK)"** button only in that case (it probes with a HEAD
    request). The app appends `SozvonApp/<version>` to its user agent, so the
    button is hidden when already inside the app.
  * **In-app fullscreen video**: the video-tile fullscreen control now works in
    the app. A bare WebView ignores the HTML5 fullscreen API, so the app
    implements `WebChromeClient` `onShowCustomView`/`onHideCustomView` (hosts the
    fullscreen view edge-to-edge; the back button leaves fullscreen first). On
    touch the control bar is click-through until tapped, so the first tap reveals
    it instead of being swallowed by an invisible button.
  * **In-app settings** via a `window.SozvonApp` JavaScript bridge (added only to
    the trusted server origin, which is all the WebView ever loads): the web
    client's settings drawer gains an **"App"** section — shown only inside the
    app — with **"Change server"** (reopens the address screen) and **"Reset
    login on this device"** (wipes the saved remember-me token). The address
    screen also gains a **"Reset login data"** action, reachable via the
    "Change server" launcher shortcut.
  * **Deploy a server from the app** (`DeployActivity`, `deploy/SshDeployer.kt`).
    The address screen offers "no server yet?", which asks for a VPS, its SSH
    credentials and a TLS mode, then installs Sozvon on it and comes back with
    the address and the operator password.

    The app does **not** implement the installation: it uploads
    `contrib/install.sh` — the same script a person runs by hand, bundled as
    an asset — starts it detached, and reports what its state file says. The
    install therefore survives the phone sleeping or changing network, which
    over two to five minutes it will: the app polls
    `/var/lib/sozvon-install/state.json` and reconnects rather than holding an
    SSH session open.

    A failed install says **what happened and what to do now**, in the app's
    language, instead of the installer's English line, which addresses
    someone running the script by hand and can name flags the app does not
    offer. `install.sh` writes a stable `code` for each kind of failure to its
    state file (`port-in-use`, `version-unknown`, `public-ip-unknown`, …); the
    Android and desktop apps turn it into a sentence and keep the original
    line below it for a bug report. A test checks that both apps know every
    code the installer can write (tasks#19).

    The **host key is confirmed explicitly** — the fingerprint is shown before
    anything is sent, a changed key is a louder prompt showing the old value,
    and accepted keys are remembered per host and port. Accepting silently
    would hand root on the user's server to anyone in the middle. The SSH
    password is never stored; the operator password reaches the installer
    through the environment rather than the command line, since
    `/proc/<pid>/cmdline` is world-readable. SSH is `com.github.mwiede:jsch`,
    the maintained JSch fork (pure Java, no NDK). An **HTTPS port** and a
    **download mirror** can be given for hosts where 443 is taken or GitHub
    is unreachable.

    A server installed with the **self-signed** mode is reachable afterwards
    because the app **pins that exact certificate** (`deploy/CertPins.kt`):
    the installer reports its SHA-256 over the authenticated SSH session, the
    app stores it per host, and `onReceivedSslError` accepts that one
    certificate and refuses everything else — including the same host later
    presenting a different one, which is reported as a changed certificate
    rather than waved through. Accepting anything merely because it is
    self-signed would leave the connection open to whoever can answer for the
    address, which is what TLS is there to prevent.

  * **Managing the server it installed.** A saved server's menu also reaches
    the machine, not just this app's memory of it: *reinstall* runs the
    installer over it (a new version, or a repair, keeping rooms, invite links
    and the operator password), *clean reinstall* purges and installs as if the
    machine were new, and *delete* takes Sozvon off it — with a checkbox deciding
    whether its rooms and accounts go too. A deletion drops the card as well,
    since it would otherwise point at nothing. SSH credentials are asked for
    each time: the app stores the host key, never the credentials, so there is
    nothing to reuse from the install.

  * **Back leaves the server.** On a server's first page, back used to send
    the app to the background, so once inside there was no way to the server
    list at all except the launcher shortcut or a link buried in the web
    client's settings. It now returns to the list, dropping the page rather
    than hiding it — a WebView left loaded keeps its call, camera and
    microphone with nothing on screen to stop it. During a call the app asks
    first, and keeping the call (the old behaviour) stays the default answer.
    One WebView serves every server, so its history is cleared once a newly
    opened server's page is up: otherwise back walks through the `about:blank`
    left by the previous departure — a white screen — and then back into a
    server the user had already left.

  * **Saved servers** (`ServerStore`): the address screen lists every server
    the app has been to as a card — its name, its address and whether its
    certificate is pinned — with rename and remove behind the card's menu.
    The app used to remember exactly one address, so opening a second server
    cost you the first and the deploy wizard overwrote whatever was there;
    an installed server now joins the list. Stored as JSON in the app's own
    preferences, with the old single `server_url` key still written for the
    most recent entry (and migrated into the list on first read). While there
    was one address, `shouldOverrideUrlLoading` compared a link's host against
    *it*; it now compares against the page doing the navigating, which is the
    server actually on screen.

  * **"Open in the app" deep link**: the app registers an `sozvon://open?u=<https
    url>` scheme. When the server serves an APK, an Android *browser* shows an
    **"Open in the app"** button pointing at an `intent://` URL that launches the
    installed app (opening the linked server) and, when the app is absent, lets
    the browser fall back to the APK download. Desktop browsers keep the plain
    download link.

### Desktop app

  * `desktop/` holds an **Electron client** (no upstream equivalent): a window
    onto the web client, a launcher for picking a server and room, and the
    same **deploy-to-a-VPS wizard** as the Android app. Imported from a
    separate repository as a fresh commit rather than with its history, which
    contained a development hostname.
  * Both clients drive `contrib/install.sh` over SSH instead of
    reimplementing the install, so the installation logic has one
    implementation, is testable without either client, and is the same thing
    a person runs by hand. The installer is **not duplicated** in the desktop
    tree: `desktop/scripts/sync-installer.js` copies it in at package time and
    the copy is git-ignored, so the two cannot drift.
  * **A loaded server is never a dead end.** An application menu carries
    "change server" (`Ctrl+Shift+S`), a login reset and reload (`Ctrl+R`, `F5`
    — the app previously had no reload binding at all); the menu bar is hidden
    on the app's own screens and shown while a server's page is loaded, which
    is when there is nothing else to steer by. The preload also exposes the
    same `window.SozvonApp` bridge as the Android app, so the web client reveals
    its **App** section — "change server", "reset login" — inside the desktop
    client too, with no server-side change. A main-frame load failure returns
    to the launcher with the reason shown instead of leaving the browser's own
    error page in a window with no controls.
  * **Saved servers** (`config.servers`): the launcher lists every server the
    client has been to as a card — name, address, last room, and whether its
    certificate is pinned — with *open*, *rename* and *remove*. Recent rooms
    belong to the server they were opened on rather than to the app. A server
    installed by the deploy wizard is added to the list instead of replacing
    the one already there, and a configuration written by an earlier build is
    migrated into the list on first load.
  * **Electron 44** (Chromium 152). Electron 32 was Chromium 128, which has no
    `RTCRtpScriptTransform`; the client correctly concluded it could not
    encrypt, and every room with `require-e2ee` refused the desktop app while
    the same call from Chrome went through.
  * **On duty in the tray.** The close button hides the window instead of
    quitting (switchable), the app can start with Windows straight into the
    tray (off by default), and a single-instance lock hands a second launch to
    the copy already running. The tray menu says whether anyone would hear a
    knock right now, and offers the operator room. Duty is derived from the
    page, not remembered: the client reports the operator dashboard over the
    bridge (`setHub`) and any navigation ends it. `backgroundThrottling` is off
    for the content layer, or a hidden window's timers drop to one tick a
    minute and the dashboard's three-second poll with them.
  * **Knocks above other windows.** The web client hands each lobby knock to
    the host (`SozvonApp.knock` / `knockGone` / `onKnockAction`) as a
    translated sentence plus the buttons that make sense for it — "admit &
    join" from the dashboard, admit/deny inside a room — and the app shows it
    in a small always-on-top window of its own (level `screen-saver`, so above
    full-screen video), shown inactive so it never takes the keyboard. It
    exists only while the app is not the window in front, ends when the knock
    ends wherever that happened, and stays closed once closed by hand. The
    client keeps polling while hidden only when the host says `worksHidden`;
    in a browser tab hidden still means the user left. Not yet: knocks at
    other rooms while the operator is inside a call — that needs a second,
    background connection to the hub.

### Operations / self-hosting

  * **Anonymous connection log**, `-log-connections` (`rtpconn/connlog.go`,
    off by default). Upstream says nothing about why someone dropped out of a
    call: a page reload closes the websocket with 1001, which counts as
    normal and is not logged, and ICE failures are handled silently. With the
    flag, every session start and end (with the reason: close code, the 45 s
    timeout, a lost connection), join and leave, and ICE state of every up
    and down connection is logged, with the time since it began; a connected
    ICE state adds the selected pair as type and protocol, and for a relay
    how the server reaches it (`relay/udp(via tls)`). A participant is a
    six-hex tag, a hash of their client id salted per server run: lines
    about one person in one call go together, nothing leads back to a name.
    No addresses, usernames or group names; error texts, which carry
    addresses, are reduced to their kind.
    The client reports its side too (`sozvon-quality` messages): each
    settled change of a stream's quality level with the RTT, jitter and loss
    that caused it, each bitrate cap a receiver asks for and a sender
    applies, and the "own link degraded" judgement. Only changes are sent;
    the server checks every field, drops free text, and rate-limits reports
    to a burst of 20 and one per 3 s. Nothing is logged without the flag.
  * **Automatic video incident diagnostics** with `-log-connections`.
    For a camera that was already showing video, the browser reports brief
    greying, detected freezes and recovery. Its report contains fixed event
    and ICE states, transport protocol, and available changes in frame and
    RTP packet counters. These separate an interface effect from a lack of
    video reception, decoding, or display. The browser neither reads pixels
    nor records media. It sends no raw WebRTC statistics, candidate addresses,
    device IDs, room names, or usernames. A short, bounded in-memory queue can
    bridge a signalling interruption. The server checks stream ownership and
    allowed fields, and rate-limits incidents separately from quality reports.
    Incident lines use the same salted tags and journal retention as the
    other connection logs.
  * **Falling back from TURN over UDP** (`static/turn-fallback.js`). A relay
    reached over UDP carries a call much better than one over TCP/TLS, where
    one lost packet holds up everything behind it; but some networks drop or
    throttle UDP, sometimes only once real volume starts, after ICE has
    already chosen it, and a plain ICE restart picks the same path again.
    The client watches the path each connection uses (`getStats()`: the
    selected pair's local candidate and its `relayProtocol`). When a
    connection on a UDP relay fails, stays disconnected for 6 s, or loses
    15% or more of its packets for five polls in a row, UDP is taken out of
    the ICE configuration (`setConfiguration`), every connection restarts
    ICE over what is left, and the decision is kept in `localStorage` for six
    hours, so the next call on the same network starts on TCP/TLS. With no
    UDP relay configured nothing changes. A network that blocks UDP outright
    needs none of this: ICE never selects the UDP relay. Both the client's
    path and a fallback are reported to the connection log
    (`client path relay via udp`, `gives up UDP (loss)`).
    **Stalled incoming audio on UDP** can be detected even while ICE says
    connected. For a negotiated, unmuted audio track, the browser compares its
    receive counter with fresh packet counts from the SFU. If the SFU keeps
    sending and the browser receives nothing, only that receive connection
    tries TURN over TCP/TLS. It keeps the relay once audio packets arrive,
    or restores the earlier configuration after ten seconds. This decision
    is not remembered for future calls.
    **UDP given up for loss gets one more chance in the same call.** Loss is
    weaker evidence than a path that fails or stays down, and TCP does not
    cure it, only turns it into delay. On 2026-11-11 a ten-second burst put
    one side of a call on the TCP relay for the rest of the hour, the other
    side followed on a lossy mobile uplink, and every stall of the TCP path
    then left the audio one to three seconds behind the picture. Three
    minutes after giving UDP up for loss the client puts it back, restarts
    ICE and forgets the remembered decision (`Retry`, `forget`;
    `tries UDP again after loss` in the connection log). If UDP loses
    packets again it is given up as before and stays so for the rest of the
    call. A path given up as failed or disconnected is not retried.
    The same covers **direct UDP to the server**, when the server allows
    direct paths (no `-relay-only`): a direct path over UDP that breaks
    in the same ways gives UDP up too, and giving up also switches the
    policy to relay-only, so the browser ends up on the relay over TCP/TLS.
    **The decision is about a network, not a browser** (`rtpconn/network.go`).
    On 2026-10-12 UDP given up under a VPN stayed given up after the VPN
    was turned off, and the call ran over the TCP relay for an hour on a
    network where UDP worked. A browser forced to relay cannot see its own
    public address, but the server can: after the handshake, and again on
    every resumed connection, it sends `sozvon-network`, a tag for the
    client's network -- a salted SHA-256 of its /24 (IPv4) or /56 (IPv6),
    16 hex digits, the salt new at every start, so the tag gives nothing
    away and cannot be matched across restarts. The decision is stored per
    tag (at most 16 networks), and a session resumed from a network other
    than the one UDP was given up on, and not known to be broken itself,
    puts UDP back in every connection and restarts them
    (`tries UDP again on a new network` in the connection log). A server
    restart only makes the decision be taken again. Behind a reverse proxy
    the server needs `-trusted-proxy`, and the proxy must send
    `X-Forwarded-For` on the websocket too; without them every client looks
    alike and the decision behaves as before, for the whole browser.
  * **Signalling resume** (`rtpconn/resume.go`, `static/signalling-resume.js`,
    `protocol.js`). Upstream ties a session to its websocket: when the
    socket went silent for 45 s the server removed the participant, media
    and all, and the client tore everything down at 50 s. The websocket and
    the media travel on different paths, and on 2026-10-02 a participant
    whose audio and video were flowing fine dropped out of a call this way.
    A client that asks (`kind: "sozvon-resumable"` in its handshake) now gets
    a secret; when its socket dies, or says nothing for 20 s, it opens a new
    one and presents its id and the secret (`kind: "sozvon-resume"`), and the
    session carries on with its peer connections untouched. Both sides
    number what they send (handshakes and the resume messages aside) and
    keep the last 512 messages or 2 MB; on resume each says how many it has
    received and the other sends the rest, so whatever was stuck in the dead
    socket arrives once, in order, and no message needs to change.
    What keeps a session waiting is its **media**: while one of its peer
    connections is ICE-connected the server waits up to two minutes for the
    client to come back. With no live media a silent client is dropped after
    25 s, and one whose socket is gone after 15 s -- sooner than upstream's
    45 s, so someone who has really gone does not linger as a phantom.
    Resumable clients are pinged after 10 s of silence and ping the server
    after 8 s, which keeps those limits safe for a healthy idle client. A
    normal close (leaving, reloading, a kick) ends the session at once, as
    before; clients that do not opt in keep upstream's rules. The connection
    log records each step (`signalling lost`, `media alive: keeping the
    session`, `signalling resumed over a new connection, N message(s)
    replayed`, `timeout (no signalling, media gone)`).
    Those 15 or 25 seconds count from whichever came last: the last message,
    or the last moment the session's media was seen alive. On 2026-10-13 a
    participant's media outlived their signalling by twenty seconds, and the
    server dropped the session one second after the media went -- eight
    seconds before the client got through to resume it -- so they came back
    as a new session and the other side saw them leave and join again. A
    client that goes altogether, socket and media at once, still goes as
    fast as before (`media gone too after … of silence: waiting for the
    client` in the connection log marks the new wait).
  * **Media back after a network change** (`static/ice-recovery.js`).
    Upstream restarts ICE only once a connection has failed, and Chrome
    says so 20–30 s after its path went away. When the path went away
    because the network changed -- on 2026-10-12 a participant on the TCP
    relay turned a VPN off -- nothing comes back by itself before then: the
    socket to the relay belonged to the old network and goes quiet rather
    than closing. The signalling resumed two seconds later, the media did
    not, and the participant reloaded the page. Now a resumed session is
    taken as a sign the network changed: every connection that is down, or
    goes down within the next 15 s, restarts ICE at once. Without a resume,
    a connection that stays disconnected for 8 s is restarted too (longer
    than the UDP fallback waits, so the two do not restart the same
    connection twice). The connection log records each restart
    (`restarts ICE after the signalling resumed`). Measured in
    `test/browser/network-change.spec.js`: media back in 6–8 s instead
    of 31 s.
  * **ICE servers for clients only** (`"clientsOnly": true` in
    `data/ice-servers.json`, `ice/ice.go`). The server's own side of a
    connection uses only the other entries; clients are offered all of them.
    Measured on 2026-09-30: STUN over UDP to the Russian relay was clean from
    a client in Russia (p95 9 ms) but held up for seconds from the Finnish
    SFU (p95 1.4–4.6 s) while ICMP on the same path was clean. So the relay
    over UDP is offered to clients only, and the SFU keeps reaching it over
    TLS. The client-side fallback above cannot see the server's side, which
    is why this has to be decided on the server.
  * **Datagrams over 1500 bytes are read whole** (`group/udpsize.go`).
    pion's ICE layer reads UDP into 8192-byte buffers, but its WebRTC layer
    read each datagram into 1500 bytes and dropped one that did not fit
    (`mux: failed to read from packetio.Buffer short buffer`). On 2026-10-12
    a participant under a VPN produced 126 of those in ten seconds while the
    server measured 15.6% loss on their stream. The WebRTC layer now reads
    as much as the ICE layer (`SetReceiveMTU(8192)`). Browsers do not send
    RTP that large, so something on that path glued or grew the datagrams,
    and which is not known yet: with `-log-connections` the server logs, every
    ten seconds that saw any, how many datagrams over 1500 bytes arrived and
    their commonest sizes, with no addresses (`udp: 12 datagram(s) over 1500
    bytes in 10s, largest 2456, commonest 2456×5 …`). Sizes in multiples of a
    browser's packet would point at coalescing on the way; others at
    datagrams sent that large.
  * **Static files are compressed** (`webserver/compress.go`). Upstream serves
    them uncompressed through its own file handler; the client's first load was
    808 KB, of which ~500 KB was text. A room now loads in 160 KB. Compressing
    inside a handler needs care and the code documents each point: a distinct
    ETag for the gzipped representation (a shared one lets a cache hand a
    gzipped body to a client that cannot decode it), `Vary: Accept-Encoding`,
    no `Content-Length`, `Range` dropped rather than answered wrongly, only
    200s compressed, already-compressed types excluded, and `gzip;q=0` honoured
    as the refusal it is.
  * **The vendored Font Awesome webfonts are subset** to the glyphs the client
    uses: 154 KB → 3 KB, since woff2 is already Brotli-compressed and gzip does
    nothing for it. `contrib/subset-fontawesome.py` regenerates them and must
    be re-run when an icon is added — otherwise the new icon silently renders
    as nothing. See CONTRIBUTING.md.

  * **Built-in Let's Encrypt** via a `-letsencrypt host[,host]` flag: the
    server obtains and renews TLS certificates itself (the standard library's
    `autocert`), with no certbot or reverse proxy. The ACME **TLS-ALPN-01**
    challenge is answered on the main 443 listener; a best-effort plain-HTTP
    server on **:80** adds **HTTP-01** and an http→https redirect (a failure to
    bind :80 — e.g. no `CAP_NET_BIND_SERVICE` — is logged, not fatal, since
    TLS-ALPN-01 still works). Certificates are cached under `data/acme/`. The
    flag is mutually exclusive with `-insecure`; the existing `data/cert.pem` +
    `data/key.pem` path is unchanged when it is absent. (Adds an indirect
    dependency on `golang.org/x/text`, pulled in by `autocert`'s IDNA host
    handling.)
  * **`/healthz`** — an unauthenticated, never-cached **liveness** endpoint
    answering `200 ok` (GET/HEAD) while the HTTP server is up, with no
    dependency on any subsystem. For load balancers, uptime monitors and
    systemd/container health checks.
  * **`--purge`** in the installer: `--uninstall` stops and removes the
    service and deliberately leaves `data/` and `groups/` — rooms, operator
    accounts, invite links, certificates — so installing again picks them up.
    `--purge` deletes those too, along with the service account, and refuses
    to run when `--prefix` names a system directory, since deleting the wrong
    tree recursively as root cannot be walked back. This is what the clients
    drive for "delete the server" and "clean reinstall".
  * A sample **systemd unit** (`contrib/systemd/sozvon.service`) running as a
    dedicated unprivileged user with `CAP_NET_BIND_SERVICE` and the usual
    sandboxing (`ProtectSystem=strict`, `ReadWritePaths` limited to
    `data/`, `groups/`, `recordings/`).

### Security hardening

  * **TURN over TLS from the built-in relay** (`-turn-tls`). The built-in
    TURN server only ever offered cleartext listeners — upstream advertises
    `turn:` and never `turns:` — so a deployment that wanted a relay whose
    traffic is not recognisable on the wire had to run coturn beside it. That
    is a real gap rather than a theoretical one: TURN's magic cookie sits in
    the first bytes of every packet, which is the easiest thing on the wire
    for a middlebox to key on, and it is exactly what a network that filters
    by protocol looks for. `-turn-tls <hostname>[:port]` now wraps a listener
    in TLS with **the certificate the web server already holds** (Let's
    Encrypt or `data/cert.pem` alike) and advertises a `turns:` URL, so the
    single binary that was the point of the project stays a single binary.

    Three details the implementation had to get right. The option takes a
    *name*, not an address, because a `turns:` URL is validated against the
    certificate and upstream's listener bookkeeping records bare IPs — hence
    a distinct address type (`tlsAddr`) that `ICEServers` can tell apart from
    a cleartext TCP listener. The certificate is read **at handshake time**,
    not when the listener is built, because `galene.go` calls `ice.Update()`
    — which starts the TURN server — before `webserver.Serve()`, which is
    what loads the certificate; binding it eagerly would have captured nil.
    And `-turn-tls` starts the built-in server even when
    `data/ice-servers.json` exists — a TLS listener is normally wanted
    *alongside* the relays that file configures — while leaving what `-turn
    auto` means alone: the cleartext listeners still stand down whenever
    that file is present. Without that second half, asking for a TLS relay
    would silently reopen a cleartext one on exactly the deployments that
    had taken the trouble to close it, which is how the production
    deployment here is configured.

    Tested end-to-end rather than by inspection — `turnserver_test.go`
    allocates on the listener as a client would, TLS on the wire and TURN
    inside — plus a live run confirming the certificate reaches the TURN
    port from the web server. Known limitation: a self-signed certificate
    does not work, since browsers validate `turns:` independently of the
    page, and sharing the web server's own 443 is not implemented yet (it
    needs a first-byte demultiplexer; see the note in
    [galene-install.md](galene-install.md)).

    **What it does not fix, measured on a real deployment.** Taken to
    production and tested with the external relay removed, so the TLS relay
    was the only path media could take: the call failed, and `ss -tin` on the
    live connections said why. Two clients on different networks, both
    identical: retransmissions about half of everything sent, the retransmit
    timeout doubled six or seven times to 31 seconds, the congestion window
    collapsed to one segment, the segment size driven from 1460 down to 128,
    and seven kilobytes stuck in the send queue that never drained — while
    the client-to-server direction stayed healthy, and the server's own
    connections to the same port were pristine. That is not a blocked port or
    a recognised protocol; it is an established flow being shaped, in one
    direction. Both clients being affected rules out any one carrier: what
    they share is the address answering them, which on that host also
    terminates VPN protocols.

    So the disguise cannot help there — it hides the content, and what is
    penalised is the destination. That deployment needs a different address,
    not a different transport, and the flag was removed from it again rather
    than leave clients waiting on a path that cannot carry media. The feature
    is kept because the case it was built for is the ordinary self-hoster,
    whose alternative today is cleartext TURN on port 1194 — which is the
    OpenVPN port, and is exactly what stopped working on that same host
    earlier.
  * **The generated operator password no longer outlives the install.** The
    installer hands its result back through
    `/var/lib/sozvon-install/result.json`, which carries that password in clear
    (mode 0600, root) because that is the contract both clients read. Its own
    closing message told the reader to delete the file once they had it, and
    nothing ever did — so a password the app's result screen calls *"shown
    only once"* was in fact sitting on the server permanently, for anyone who
    later gained root (or the docker group, which amounts to the same). Both
    clients now delete it as soon as the JSON has parsed — after the parse on
    purpose, since deleting first would destroy the password on a file that
    turned out to be unreadable — and treat a failed delete as non-fatal: the
    server is up and the user has what they came for. The account itself was
    never the problem; it is stored bcrypt-hashed, as `type: bcrypt` in the
    group file.
  * **Escalating delay on failed logins** (`authlimit/`): after each failed
    authentication from an address the response is delayed exponentially —
    200 ms, 400 ms, 800 ms … capped at 15 s — instead of upstream's fixed
    200 ms (or, on some paths, no delay at all). The record is cleared by a
    successful login and forgotten after 10 minutes idle.
  * One shared per-IP failure counter covers **every authentication surface**,
    so a guesser cannot dodge the delay by switching paths: the WebSocket
    group join (the normal user/operator login), the `/recordings/` pages
    (HTTP basic auth, upstream: fixed 200 ms), and the `/galene-api/`
    administrative API (upstream: no delay). A credential-less request — the
    browser's initial basic-auth probe — is not counted as a failure.
  * **Temporary ban after too many failures**: the 10th failed attempt from
    an address blocks it for **15 minutes** — further logins are refused
    before any password is even looked at (the web client shows the reason;
    HTTP surfaces answer `429` with a `Retry-After`). The **last 3 attempts
    before the ban carry an explicit warning** in the login error (*“N
    attempts left before this address is temporarily blocked”*), so a
    legitimate user who is merely mistyping is never banned without notice.
    A successful login clears the count. Note the flip side of any ban:
    everyone behind the same NAT/proxy address shares it.
  * **Real client address behind a reverse proxy** (`-trusted-proxy`): a
    comma-separated list of proxy addresses or CIDR prefixes whose
    `X-Forwarded-For` is believed. The header is walked from the right,
    skipping trusted proxies, and the first other address is the client;
    entries further left were written by the client and are ignored. Off by
    default — with no list the header is never read, so it cannot be
    spoofed. Without it, every client behind a proxy shares the proxy's
    address, so one person's ten failed logins lock **everyone** out,
    operators included. The resolved address feeds the throttle and ban,
    the `Failed login from` log line, and the address an operator sees with
    `/identify`. The proxy must set the header on the WebSocket location as
    well as on the page — that is where logins happen.
  * **fail2ban integration**: every failed login is logged with the offending
    address (`Failed login from <ip> (<surface>)`), and
    `contrib/fail2ban/` ships a filter + jail so persistent guessers can
    additionally be banned at the firewall for much longer than the
    built-in 15 minutes. Behind a reverse proxy, a firewall ban on the
    logged address does not stop traffic that arrives via the proxy — and
    without `-trusted-proxy` the logged address *is* the proxy's, so a
    firewall ban would cut off every client.

### Dev / build

  * **`-dev` flag** (`webserver`): disables static-asset cache headers so client
    changes show up on reload during development. Off in production.

## Planned

Planned work is no longer listed here. It lives on the task board, one item
per issue, with a type and a priority — this file kept a second copy that
nobody reconciled, and for months the board did not carry a single one of the
thirteen entries this section held.

**This file records what the fork has already done.** What it is going to do
is a question for the board.

## Lessons

Not plans, and not visible in any diff — things that cost time once and should
not cost it twice.

**A token is not always a colour.** Replacing 342 colour literals with
tokens was mostly mechanical, and every bug it produced had the same shape: a
value that was not a *colour* but a *difference*. A fully transparent border
reserving space for the active-speaker ring became a visible grey frame around
every tile. Two `rgba` black scrims that darken video for legibility became
white washes. Five hover states collapsed onto their own base value when
`--accent-2` — used almost exclusively *as* the hover of `--accent` — was
folded into it, and two more lost their only cue when `filter: brightness()`
ended up over a fill that was now pure white. None of these look wrong in a
diff; they look wrong on screen. When touching the remaining literals, check
pairs (base vs `:hover`, fill vs text on it) rather than single declarations —
comparing a rule against its pre-change self is what actually found them.
