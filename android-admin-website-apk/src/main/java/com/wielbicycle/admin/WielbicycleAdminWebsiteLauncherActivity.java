package com.wielbicycle.admin;

import android.net.Uri;

import com.google.androidbrowserhelper.trusted.LauncherActivity;

public final class WielbicycleAdminWebsiteLauncherActivity extends LauncherActivity {
    @Override
    protected Uri getLaunchingUrl() {
        return Uri.parse(getString(R.string.wielbicycle_admin_website_url));
    }
}
