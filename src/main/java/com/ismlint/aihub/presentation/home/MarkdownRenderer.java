package com.ismlint.aihub.presentation.home;

import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.graphics.Typeface;
import android.text.SpannableString;
import android.text.Spanned;
import android.text.style.BackgroundColorSpan;
import android.text.style.ForegroundColorSpan;
import android.text.style.StyleSpan;
import android.text.style.TypefaceSpan;
import android.text.style.URLSpan;
import android.text.style.ReplacementSpan;
import android.view.Gravity;
import android.view.ViewGroup;
import android.widget.Button;
import android.widget.HorizontalScrollView;
import android.widget.LinearLayout;
import android.widget.TextView;

import androidx.annotation.NonNull;
import androidx.core.content.ContextCompat;

import com.ismlint.aihub.R;

import java.util.regex.Matcher;
import java.util.regex.Pattern;

/** Small, dependency-free renderer for the markdown subset used by chat replies. */
final class MarkdownRenderer {
    private static final Pattern INLINE = Pattern.compile("(`[^`]+`)|(\\*\\*[^*]+\\*\\*)|(\\*[^*]+\\*)|(\\[([^]]+)\\]\\(([^)]+)\\))");

    private MarkdownRenderer() { }

    static void render(@NonNull Context context, @NonNull LinearLayout bubble, @NonNull String source) {
        String[] lines = source.split("\\n", -1);
        StringBuilder paragraph = new StringBuilder();
        boolean inCode = false;
        StringBuilder code = new StringBuilder();
        for (String line : lines) {
            if (line.trim().startsWith("```")) {
                if (inCode) addCodeBlock(context, bubble, code.toString());
                inCode = !inCode;
                code.setLength(0);
            } else if (inCode) {
                if (code.length() > 0) code.append('\n');
                code.append(line);
            } else if (line.trim().isEmpty()) {
                addParagraph(context, bubble, paragraph.toString());
                paragraph.setLength(0);
            } else {
                if (paragraph.length() > 0) paragraph.append('\n');
                paragraph.append(line);
            }
        }
        if (inCode) addCodeBlock(context, bubble, code.toString());
        else addParagraph(context, bubble, paragraph.toString());
    }

    private static void addParagraph(Context context, LinearLayout bubble, String text) {
        if (text.isEmpty()) return;
        TextView view = new TextView(context);
        view.setText(inline(text, context));
        view.setTextColor(ContextCompat.getColor(context, R.color.auth_text));
        view.setTextSize(15);
        view.setLineSpacing(3, 1.0f);
        view.setLinksClickable(true);
        view.setAutoLinkMask(0);
        if (text.startsWith("#")) view.setTypeface(Typeface.DEFAULT, Typeface.BOLD);
        bubble.addView(view, new LinearLayout.LayoutParams(-1, -2));
    }

    private static void addCodeBlock(Context context, LinearLayout bubble, String code) {
        LinearLayout block = new LinearLayout(context);
        block.setOrientation(LinearLayout.VERTICAL);
        block.setPadding(12, 10, 12, 10);
        block.setBackgroundResource(R.drawable.bg_code_block);
        TextView codeView = new TextView(context);
        codeView.setText(code);
        codeView.setTextColor(ContextCompat.getColor(context, R.color.code_text));
        codeView.setTypeface(Typeface.MONOSPACE);
        codeView.setTextSize(13);
        codeView.setLineSpacing(2, 1.0f);
        HorizontalScrollView scroll = new HorizontalScrollView(context);
        scroll.setFillViewport(false);
        scroll.addView(codeView, new ViewGroup.LayoutParams(-2, -2));
        block.addView(scroll, new LinearLayout.LayoutParams(-1, -2));
        Button copy = new Button(context);
        copy.setText(R.string.copy_code);
        copy.setAllCaps(false);
        copy.setTextSize(12);
        copy.setGravity(Gravity.START | Gravity.CENTER_VERTICAL);
        copy.setOnClickListener(v -> {
            ClipboardManager manager = (ClipboardManager) context.getSystemService(Context.CLIPBOARD_SERVICE);
            if (manager != null) manager.setPrimaryClip(ClipData.newPlainText("code", code));
            copy.setText(R.string.code_copied);
        });
        block.addView(copy, new LinearLayout.LayoutParams(-2, 40));
        LinearLayout.LayoutParams params = new LinearLayout.LayoutParams(-1, -2);
        params.topMargin = 6;
        bubble.addView(block, params);
    }

    private static SpannableString inline(String input, Context context) {
        SpannableString result = new SpannableString(input);
        Matcher matcher = INLINE.matcher(input);
        int codeColor = ContextCompat.getColor(context, R.color.code_text);
        int codeBackground = ContextCompat.getColor(context, R.color.code_background);
        while (matcher.find()) {
            if (matcher.group(1) != null) {
                result.setSpan(new RoundedCodeSpan(codeColor, codeBackground), matcher.start(), matcher.end(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
            } else if (matcher.group(2) != null) {
                result.setSpan(new StyleSpan(Typeface.BOLD), matcher.start(), matcher.end(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
            } else if (matcher.group(3) != null) {
                result.setSpan(new StyleSpan(Typeface.ITALIC), matcher.start(), matcher.end(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
            } else {
                result.setSpan(new URLSpan(matcher.group(6)), matcher.start(5), matcher.end(5), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
            }
        }
        return result;
    }

    private static final class RoundedCodeSpan extends ReplacementSpan {
        private final int foreground;
        private final int background;

        RoundedCodeSpan(int foreground, int background) {
            this.foreground = foreground;
            this.background = background;
        }

        @Override public int getSize(@NonNull Paint paint, CharSequence text, int start, int end, Paint.FontMetricsInt fm) {
            paint.setTypeface(Typeface.MONOSPACE);
            return (int) paint.measureText(text, start, end) + 12;
        }

        @Override public void draw(@NonNull Canvas canvas, CharSequence text, int start, int end, float x,
                                   int top, int baseline, int bottom, @NonNull Paint paint) {
            paint.setTypeface(Typeface.MONOSPACE);
            float width = paint.measureText(text, start, end) + 12;
            float radius = 5;
            paint.setColor(background);
            canvas.drawRoundRect(x, top + 2, x + width, bottom - 2, radius, radius, paint);
            paint.setColor(foreground);
            canvas.drawText(text, start, end, x + 6, baseline, paint);
        }
    }
}
