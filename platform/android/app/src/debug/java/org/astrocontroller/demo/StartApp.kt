package org.astrocontroller.demo

import android.content.Context
import org.astrocontroller.bridge.Bridge
import org.astrocontroller.bridge.Display

fun startApp(context: Context, display: Display): String = Bridge.startDemo(context.filesDir.absolutePath, display)
