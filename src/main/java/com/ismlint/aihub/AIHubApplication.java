package com.ismlint.aihub;

import android.app.Application;

import androidx.appcompat.app.AppCompatDelegate;

import com.ismlint.aihub.di.AppContainer;

public final class AIHubApplication extends Application {
    private AppContainer appContainer;

    @Override
    public void onCreate() {
        super.onCreate();
        appContainer = new AppContainer(this);
        applyTheme(appContainer.settingsRepository.getTheme());
    }

    public static void applyTheme(String theme) {
        if ("Light".equalsIgnoreCase(theme)) {
            AppCompatDelegate.setDefaultNightMode(AppCompatDelegate.MODE_NIGHT_NO);
        } else if ("Dark".equalsIgnoreCase(theme)) {
            AppCompatDelegate.setDefaultNightMode(AppCompatDelegate.MODE_NIGHT_YES);
        } else {
            AppCompatDelegate.setDefaultNightMode(AppCompatDelegate.MODE_NIGHT_FOLLOW_SYSTEM);
        }
    }

    public AppContainer getAppContainer() {
        return appContainer;
    }
}
