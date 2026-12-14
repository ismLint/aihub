package com.ismlint.aihub.presentation.home;

import android.animation.ArgbEvaluator;
import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.graphics.RadialGradient;
import android.graphics.Shader;
import android.util.AttributeSet;
import android.view.View;

import androidx.annotation.Nullable;
import androidx.core.content.ContextCompat;

import com.ismlint.aihub.R;

public final class WelcomeGlowView extends View {
    private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final ArgbEvaluator colorEvaluator = new ArgbEvaluator();
    private final int leftStart;
    private final int leftEnd;
    private final int rightStart;
    private final int rightEnd;
    private float colorPhase;

    public WelcomeGlowView(Context context, @Nullable AttributeSet attrs) {
        super(context, attrs);
        setLayerType(View.LAYER_TYPE_SOFTWARE, null);
        leftStart = ContextCompat.getColor(context, R.color.welcome_glow_left_start);
        leftEnd = ContextCompat.getColor(context, R.color.welcome_glow_left_end);
        rightStart = ContextCompat.getColor(context, R.color.welcome_glow_right_start);
        rightEnd = ContextCompat.getColor(context, R.color.welcome_glow_right_end);
    }

    public void setColorPhase(float phase) {
        colorPhase = phase;
        invalidate();
    }

    @Override protected void onDraw(Canvas canvas) {
        super.onDraw(canvas);
        float width = getWidth();
        float height = getHeight();
        if (width <= 0 || height <= 0) return;

        int leftColor = withAlpha((Integer) colorEvaluator.evaluate(colorPhase, leftStart, leftEnd), 0.78f);
        int rightColor = withAlpha((Integer) colorEvaluator.evaluate(colorPhase, rightStart, rightEnd), 0.72f);
        int centerColor = withAlpha(blend(leftColor, rightColor, 0.5f), 0.42f);

        // The outer stop is fully transparent. This is the important difference from
        // the old implementation: the view's bounds no longer become a visible panel.
        // Keep every radius inside the enlarged canvas. The glow reaches zero
        // before the View edge instead of using the edge as its fade boundary.
        drawGlow(canvas, width * 0.50f, height * 0.50f,
                width * 0.43f, height * 0.43f, withAlpha(centerColor, 0.34f));
        drawGlow(canvas, width * 0.34f, height * 0.58f,
                width * 0.30f, height * 0.34f, leftColor);
        drawGlow(canvas, width * 0.67f, height * 0.42f,
                width * 0.30f, height * 0.34f, rightColor);
        drawGlow(canvas, width * 0.50f, height * 0.50f,
                width * 0.22f, height * 0.24f, centerColor);
    }

    private void drawGlow(Canvas canvas, float centerX, float centerY, float radiusX, float radiusY, int color) {
        canvas.save();
        canvas.scale(1f, radiusY / radiusX, centerX, centerY);
        paint.setShader(new RadialGradient(centerX, centerY, radiusX,
                color, 0x00000000, Shader.TileMode.CLAMP));
        canvas.drawCircle(centerX, centerY, radiusX, paint);
        paint.setShader(null);
        canvas.restore();
    }

    private static int withAlpha(int color, float alpha) {
        return (color & 0x00FFFFFF) | ((int) (255f * alpha) << 24);
    }

    private static int blend(int first, int second, float amount) {
        int red = (int) (android.graphics.Color.red(first) * (1f - amount)
                + android.graphics.Color.red(second) * amount);
        int green = (int) (android.graphics.Color.green(first) * (1f - amount)
                + android.graphics.Color.green(second) * amount);
        int blue = (int) (android.graphics.Color.blue(first) * (1f - amount)
                + android.graphics.Color.blue(second) * amount);
        return android.graphics.Color.rgb(red, green, blue);
    }
}
