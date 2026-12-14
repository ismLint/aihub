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

        int leftColor = (Integer) colorEvaluator.evaluate(colorPhase, leftStart, leftEnd);
        int rightColor = (Integer) colorEvaluator.evaluate(colorPhase, rightStart, rightEnd);

        drawGlow(canvas, width * 0.37f, height * 0.56f, width * 0.52f, height * 0.72f, leftColor);
        drawGlow(canvas, width * 0.64f, height * 0.43f, width * 0.48f, height * 0.67f, rightColor);
    }

    private void drawGlow(Canvas canvas, float centerX, float centerY, float radiusX, float radiusY, int color) {
        canvas.save();
        canvas.scale(1f, radiusY / radiusX, centerX, centerY);
        paint.setShader(new RadialGradient(centerX, centerY, radiusX,
                color, color & 0x22FFFFFF, Shader.TileMode.CLAMP));
        canvas.drawCircle(centerX, centerY, radiusX, paint);
        paint.setShader(null);
        canvas.restore();
    }
}
