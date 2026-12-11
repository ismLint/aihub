package com.ismlint.aihub;

import android.app.Application;

import com.ismlint.aihub.di.AppContainer;

public final class AIHubApplication extends Application {
    private AppContainer appContainer;

    @Override
    public void onCreate() {
        super.onCreate();
        appContainer = new AppContainer(this);
    }

    public AppContainer getAppContainer() {
        return appContainer;
    }
}
