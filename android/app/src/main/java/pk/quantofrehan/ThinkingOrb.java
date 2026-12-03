package pk.quantofrehan;

import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.RadialGradient;
import android.graphics.RectF;
import android.graphics.Shader;
import android.util.AttributeSet;
import android.view.View;

/**
 * The console's core (owner order 2026-11-27: "remove this ORB feature ... give
 * it a new ORB type/Jarvis type feature").
 *
 * The photographed sun inside a wireframe cloud is retired. The station under
 * the brand is an instrument now, the way a targeting console reads: a ring of
 * compass ticks that ignite one by one as a radar sweep passes them, three
 * arc rings turning at their own speeds around a breathing reactor core, two
 * satellites on their own orbits with their trails, a scan line crossing the
 * field, and the four corner brackets of a live sight. Nothing is a picture of
 * anything: every mark is an instrument mark, drawn in the theme's own accent,
 * so the same view reads as the console's own head on every theme.
 *
 * The budget is the same as the old orb's promise: one View, zero relay
 * requests, no allocation on the frame path. The tick table, the arc
 * rectangles and the core's gradient are built once in onSizeChanged; every
 * frame touches preallocated paints, floats, rectangles and a fixed loop.
 *
 * start() and stop() stay the only public controls, wired to MainActivity's
 * startHud and stopHud behind the market gate. A parked view repaints the pose
 * the loop last drew, fully lit and still, so a closed market never shows a
 * moving instrument and never blanks the station either (SO-3).
 */
public class ThinkingOrb extends View {

    /** One completed picture every 33ms, the old orb's own frame budget. */
    private static final long FPS_MS = 33L;

    /** The compass: 96 ticks, one every 3.75 degrees. */
    private static final int TICKS = 96;

    /** The wake ramp, so the instrument grows out of the dark. */
    private static final float WAKE_SECONDS = 2.0f;

    /** The pose a parked view shows when the loop never reached a frame. */
    private static final float PARKED_SECONDS = 2.0f;

    /** The console's own instrument cyan, until the theme speaks. */
    private static final int DEFAULT_INK = 0xFF3FE0FF;

    /**
     * The compass circle's dark body (owner order 2026-12-03). Near black on
     * every theme, because its job is to hide the tick ends behind it, not to
     * be read as a colour of its own.
     */
    private static final int DARK_RING = 0xFF07050A;

    private final Paint ringPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Paint arcPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Paint tickPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Paint corePaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Paint sweepPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Paint satellitePaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Paint hotPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    /**
     * The dark body of the compass circle (owner order 2026-12-03: "make the
     * very outer ring of the ORB dark in a sense that the little tiny lines in
     * circle hide behind it"). It is the band the tick ends finish inside, so
     * they are hidden by the ring instead of burning through it.
     */
    private final Paint shadePaint = new Paint(Paint.ANTI_ALIAS_FLAG);

    /** The three arc rings' own rectangles, rebuilt once per size. */
    private final RectF outerArc = new RectF();
    private final RectF middleArc = new RectF();
    private final RectF innerArc = new RectF();
    private final RectF coreArc = new RectF();

    private float cx;
    private float cy;
    private float reach;
    /**
     * Where every tick FINISHES, and so the radius of the compass circle.
     * Owner order 2026-11-27 (third pass): the circle used to stand on the
     * ticks' inner ends; it takes their outer end now, so it is read from
     * outside the little lines at the exact point they start on.
     */
    private float tickOuter;

    private int ink = DEFAULT_INK;
    private RadialGradient coreGradient;

    private boolean built;
    private boolean running;
    private long clockAnchor = System.currentTimeMillis();
    private long lastFrameAt = -1L;
    private float lastSeconds;
    private float frozenSeconds = -1f;

    public ThinkingOrb(Context context) {
        super(context);
        init();
    }

    public ThinkingOrb(Context context, AttributeSet attrs) {
        super(context, attrs);
        init();
    }

    public ThinkingOrb(Context context, AttributeSet attrs, int style) {
        super(context, attrs, style);
        init();
    }

    private void init() {
        ringPaint.setStyle(Paint.Style.STROKE);
        ringPaint.setStrokeCap(Paint.Cap.ROUND);
        arcPaint.setStyle(Paint.Style.STROKE);
        arcPaint.setStrokeCap(Paint.Cap.ROUND);
        tickPaint.setStyle(Paint.Style.STROKE);
        tickPaint.setStrokeCap(Paint.Cap.ROUND);
        sweepPaint.setStyle(Paint.Style.STROKE);
        sweepPaint.setStrokeCap(Paint.Cap.ROUND);
        hotPaint.setStyle(Paint.Style.FILL);
        corePaint.setStyle(Paint.Style.FILL);
        satellitePaint.setStyle(Paint.Style.FILL);
        shadePaint.setStyle(Paint.Style.STROKE);
        shadePaint.setColor(DARK_RING);
        setInk(ink);
    }

    /**
     * Starts the frame loop; a second call while running is a no-op. The
     * clock is NOT reset, so a resume replays from the frozen second and the
     * instrument neither blanks nor restarts its wake.
     */
    public void start() {
        if (running) {
            return;
        }
        running = true;
        clockAnchor = frozenSeconds >= 0f
                ? System.currentTimeMillis() - (long) (frozenSeconds * 1000f)
                : System.currentTimeMillis();
        lastFrameAt = -1L;
        postInvalidateOnAnimation();
    }

    /** Parks the loop on the pose it last drew, lit and still. */
    public void stop() {
        if (!running) {
            return;
        }
        running = false;
        frozenSeconds = lastSeconds;
        lastFrameAt = -1L;
    }

    /**
     * The theme's accent, so the instrument is the console's own colour on
     * every theme. The core's glow is rebuilt with it.
     */
    public void setThemeInk(int color) {
        setInk(color);
        invalidate();
    }

    private void setInk(int color) {
        ink = color;
        ringPaint.setColor(ink);
        arcPaint.setColor(ink);
        tickPaint.setColor(ink);
        sweepPaint.setColor(ink);
        satellitePaint.setColor(ink);
        if (built) {
            buildGradient();
        }
        invalidate();
    }

    @Override
    protected void onSizeChanged(int w, int h, int oldW, int oldH) {
        super.onSizeChanged(w, h, oldW, oldH);
        if (w <= 0 || h <= 0) {
            return;
        }
        cx = w / 2f;
        cy = h / 2f;
        reach = Math.min(w, h) / 2f - dp(9f);
        // The circle's radius is the point the majors used to reach,
        // reach + 2dp: the compass keeps the exact band of the field it
        // always covered, and only the circle's side of that band moved.
        tickOuter = reach + dp(2f);
        outerArc.set(cx - reach * 0.86f, cy - reach * 0.86f,
                cx + reach * 0.86f, cy + reach * 0.86f);
        middleArc.set(cx - reach * 0.72f, cy - reach * 0.72f,
                cx + reach * 0.72f, cy + reach * 0.72f);
        innerArc.set(cx - reach * 0.58f, cy - reach * 0.58f,
                cx + reach * 0.58f, cy + reach * 0.58f);
        coreArc.set(cx - reach * 0.34f, cy - reach * 0.34f,
                cx + reach * 0.34f, cy + reach * 0.34f);
        ringPaint.setStrokeWidth(Math.max(1f, dp(1f)));
        arcPaint.setStrokeWidth(Math.max(1f, dp(1.4f)));
        tickPaint.setStrokeWidth(Math.max(1f, dp(1.3f)));
        sweepPaint.setStrokeWidth(Math.max(1f, dp(1.2f)));
        buildGradient();
        built = true;
        invalidate();
    }

    /** The core's glow: white heart, the ink around it, nothing at the edge. */
    private void buildGradient() {
        int soft = (ink & 0x00FFFFFF) | 0x99000000;
        int faint = (ink & 0x00FFFFFF);
        coreGradient = new RadialGradient(cx, cy, Math.max(1f, reach * 0.52f),
                new int[]{0xFFFFFFFF, soft, faint}, new float[]{0f, 0.42f, 1f},
                Shader.TileMode.CLAMP);
    }

    @Override
    protected void onDraw(Canvas canvas) {
        if (!built) {
            postInvalidateOnAnimation();
            return;
        }
        if (!running) {
            drawScene(canvas, frozenSeconds >= 0f ? frozenSeconds
                    : PARKED_SECONDS);
            return;
        }
        long now = System.currentTimeMillis() - clockAnchor;
        if (lastFrameAt >= 0 && now - lastFrameAt < FPS_MS) {
            drawScene(canvas, lastSeconds);
            postInvalidateOnAnimation();
            return;
        }
        lastFrameAt = now;
        lastSeconds = now / 1000f;
        drawScene(canvas, lastSeconds);
        postInvalidateOnAnimation();
    }

    /** One whole picture of the instrument. */
    private void drawScene(Canvas canvas, float seconds) {
        float wake = Math.min(1f, Math.max(0f, seconds) / WAKE_SECONDS);
        if (wake <= 0f) {
            return;
        }
        float pulse = 1f + 0.05f * (float) Math.sin(seconds * 2.2f);
        float sweep = (seconds * 54f) % 360f;
        drawTicks(canvas, wake, sweep);
        drawArcs(canvas, wake, seconds);
        drawSweep(canvas, wake, sweep);
        drawOrbiters(canvas, wake, seconds);
        drawCore(canvas, wake, pulse, seconds);
        // Owner order 2026-12-03: the compass circle is the LAST mark of the
        // picture now, so it stands in front of the little lines instead of
        // under them. Every tick ends inside its dark body and disappears
        // behind it, which is the whole of what he asked for.
        drawRing(canvas, wake);
    }

    /**
     * The faint compass circle, drawn on the exact radius every tick starts
     * on when the ticks are read from OUTSIDE the compass (owner order
     * 2026-11-27, third pass: "you got the biggest circle inside those small
     * little circular lines. make the circle sit at the exact starting of
     * those little lines ... on the exact starting point from outside those
     * little lines").
     */
    private void drawRing(Canvas canvas, float wake) {
        // Owner order 2026-11-29 (build 151): "make the very outer ring of the
        // ORB a bit thicker, the circle that is at the very outside of the
        // ORB". The compass circle on tickOuter wears 2dp instead of its one,
        // so the ring reads as a ring and its ticks still start on it; the
        // faint circle inside keeps the one dp it had.
        //
        // Owner order 2026-11-29 (build 152): "make the very outer circle of
        // the ORB brighter like the broken circles are moving inside the ORB,
        // make the very outside circle of the ORB like those as well." The
        // broken circles are the arcs, drawn at 150 of the ink at their
        // brightest; the outside circle is drawn at that same 150 now instead
        // of its faint 70, so it burns like they do and its ticks still start
        // on it. The faint circle inside keeps its 26.
        // Owner order 2026-11-30 (build 155): "The very outer ring on the ORB,
        // make that ring darker in color." The outside circle steps back from
        // the arcs' 150 to 110 of the ink, still 2dp on the same radius and
        // still the line every tick starts on, so it reads as a ring under the
        // broken circles instead of a second, bright edge beside them. The
        // faint circle inside keeps its 26.
        // Owner order 2026-12-03: "make the very outer ring of the ORB dark in
        // a sense that the little tiny lines in circle hide behind it. Right
        // now those little lines in the circle are very visible behind the very
        // outer circle on the ORB." The ring is drawn over the ticks and the
        // beam now, and it carries an opaque near-black band wider than the ink
        // it wears, so every tick's end (11dp majors and 6dp minors alike) and
        // the beam's tip finish INSIDE the ring and are hidden by it. The ink
        // ring rides on that band at its 110, so the circle is still the
        // theme's own colour, just dark enough to be a wall.
        shadePaint.setStrokeWidth(Math.max(1f, dp(4.4f)));
        shadePaint.setAlpha((int) (255f * wake));
        canvas.drawCircle(cx, cy, tickOuter, shadePaint);
        ringPaint.setColor(ink);
        ringPaint.setStrokeWidth(Math.max(1f, dp(2f)));
        ringPaint.setAlpha((int) (110f * wake));
        canvas.drawCircle(cx, cy, tickOuter, ringPaint);
        ringPaint.setStrokeWidth(Math.max(1f, dp(1f)));
        ringPaint.setAlpha((int) (26f * wake));
        canvas.drawCircle(cx, cy, reach * 0.52f, ringPaint);
    }

    /**
     * The compass. Every tick is dim until the sweep reaches it, then it
     * burns and cools behind the beam, and every eighth tick is a long one.
     */
    private void drawTicks(Canvas canvas, float wake, float sweep) {
        for (int i = 0; i < TICKS; i++) {
            float angle = i * 360f / TICKS;
            float behind = ((sweep - angle) % 360f + 360f) % 360f;
            float heat = Math.max(0f, 1f - behind / 130f);
            float alpha = (0.22f + 0.78f * heat * heat) * wake;
            boolean major = i % 8 == 0;
            // Owner order 2026-11-27 (third pass): the circle sits on the
            // OUTSIDE start of the little lines, so every tick runs INWARD
            // from it - from tickOuter, its own 11dp (major) or 6dp (minor)
            // long - and the majors finish on the radius the circle itself
            // used to stand on. The lines cover the same band as before;
            // only which end of them the circle joins has changed.
            float to = tickOuter;
            float from = to - dp(major ? 11f : 6f);
            double rad = Math.toRadians(angle - 90f);
            float cos = (float) Math.cos(rad);
            float sin = (float) Math.sin(rad);
            tickPaint.setAlpha((int) (alpha * (major ? 235f : 150f)));
            tickPaint.setStrokeWidth(Math.max(1f, dp(major ? 1.6f : 1.1f)));
            canvas.drawLine(cx + cos * from, cy + sin * from,
                    cx + cos * to, cy + sin * to, tickPaint);
        }
    }

    /** Three arc rings, each turning at its own speed and place. */
    private void drawArcs(Canvas canvas, float wake, float seconds) {
        arcPaint.setStrokeWidth(Math.max(1f, dp(1.6f)));
        arcPaint.setAlpha((int) (150f * wake));
        canvas.drawArc(outerArc, seconds * 22f - 90f, 104f, false, arcPaint);
        arcPaint.setAlpha((int) (110f * wake));
        canvas.drawArc(outerArc, seconds * 22f + 60f, 26f, false, arcPaint);
        arcPaint.setAlpha((int) (135f * wake));
        canvas.drawArc(middleArc, -seconds * 31f, 212f, false, arcPaint);
        arcPaint.setAlpha((int) (95f * wake));
        canvas.drawArc(innerArc, seconds * 47f + 20f, 74f, false, arcPaint);
        arcPaint.setAlpha((int) (60f * wake));
        canvas.drawArc(innerArc, seconds * 47f + 160f, 30f, false, arcPaint);
    }

    /** The radar beam: a bright leading line and the wake behind it. It
     *  reaches the compass circle itself - the field's outer edge since the
     *  circle moved to the ticks' far end (owner order 2026-11-27, third
     *  pass), so the beam still sweeps the whole instrument it lights. */
    private void drawSweep(Canvas canvas, float wake, float sweep) {
        for (int k = 0; k < 26; k++) {
            float angle = sweep - k * 1.6f;
            float fade = 1f - k / 26f;
            double rad = Math.toRadians(angle - 90f);
            float cos = (float) Math.cos(rad);
            float sin = (float) Math.sin(rad);
            sweepPaint.setAlpha((int) (fade * fade * 130f * wake));
            canvas.drawLine(cx, cy, cx + cos * tickOuter,
                    cy + sin * tickOuter, sweepPaint);
        }
        double lead = Math.toRadians(sweep - 90f);
        sweepPaint.setAlpha((int) (200f * wake));
        canvas.drawLine(cx, cy,
                cx + (float) Math.cos(lead) * tickOuter,
                cy + (float) Math.sin(lead) * tickOuter, sweepPaint);
    }

    /**
     * Two satellites on their own orbits, each trailing its light. Owner
     * order 2026-11-27: both travel the SAME way round, each at its own
     * speed, so neither of them swims against the other.
     */
    private void drawOrbiters(Canvas canvas, float wake, float seconds) {
        orbit(canvas, wake, seconds * 26f + 40f, reach * 0.66f, 0.9f);
        orbit(canvas, wake, seconds * 44f + 200f, reach * 0.46f, 0.75f);
    }

    private void orbit(Canvas canvas, float wake, float angle, float radius,
                       float scale) {
        for (int k = 6; k >= 0; k--) {
            double rad = Math.toRadians(angle - k * 3.4f - 90f);
            float x = cx + (float) Math.cos(rad) * radius;
            float y = cy + (float) Math.sin(rad) * radius;
            float fade = (7 - k) / 7f;
            satellitePaint.setAlpha((int) (fade * fade * 150f * wake));
            canvas.drawCircle(x, y, dp(1.1f) * scale * (0.6f + 0.4f * fade),
                    satellitePaint);
        }
        double head = Math.toRadians(angle - 90f);
        float hx = cx + (float) Math.cos(head) * radius;
        float hy = cy + (float) Math.sin(head) * radius;
        satellitePaint.setAlpha((int) (235f * wake));
        canvas.drawCircle(hx, hy, dp(2.1f) * scale, satellitePaint);
        satellitePaint.setAlpha((int) (60f * wake));
        canvas.drawCircle(hx, hy, dp(4.4f) * scale, satellitePaint);
    }

    /** The reactor: a breathing glow, its ring, and the hot heart. */
    private void drawCore(Canvas canvas, float wake, float pulse,
                          float seconds) {
        if (coreGradient != null) {
            corePaint.setShader(coreGradient);
            corePaint.setAlpha((int) (200f * wake));
            canvas.drawCircle(cx, cy, reach * 0.5f * pulse, corePaint);
            corePaint.setShader(null);
        }
        arcPaint.setAlpha((int) (170f * wake));
        arcPaint.setStrokeWidth(Math.max(1f, dp(1.3f)));
        canvas.drawArc(coreArc, -seconds * 70f, 132f, false, arcPaint);
        arcPaint.setAlpha((int) (110f * wake));
        canvas.drawArc(coreArc, seconds * 96f, 46f, false, arcPaint);
        hotPaint.setColor(Color.WHITE);
        hotPaint.setAlpha((int) (235f * wake));
        canvas.drawCircle(cx, cy, reach * 0.055f * pulse, hotPaint);
        hotPaint.setAlpha((int) (60f * wake));
        canvas.drawCircle(cx, cy, reach * 0.115f * pulse, hotPaint);
    }

    private float dp(float value) {
        return value * getResources().getDisplayMetrics().density;
    }
}
