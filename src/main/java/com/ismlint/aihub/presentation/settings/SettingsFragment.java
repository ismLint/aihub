package com.ismlint.aihub.presentation.settings;

import android.os.Bundle;
import android.view.LayoutInflater;
import android.view.View;
import android.view.ViewGroup;
import android.widget.AdapterView;
import androidx.annotation.NonNull;
import androidx.annotation.Nullable;
import androidx.fragment.app.Fragment;
import androidx.lifecycle.ViewModelProvider;
import androidx.navigation.Navigation;
import com.ismlint.aihub.AIHubApplication;
import com.ismlint.aihub.BuildConfig;
import com.ismlint.aihub.R;
import com.ismlint.aihub.databinding.FragmentSettingsBinding;

public final class SettingsFragment extends Fragment {
    private FragmentSettingsBinding binding;
    private SettingsViewModel viewModel;
    @Nullable @Override public View onCreateView(@NonNull LayoutInflater inflater, @Nullable ViewGroup container, @Nullable Bundle state) {
        binding = FragmentSettingsBinding.inflate(inflater, container, false); return binding.getRoot();
    }
    @Override public void onViewCreated(@NonNull View view, @Nullable Bundle state) {
        AIHubApplication app = (AIHubApplication) requireActivity().getApplication();
        viewModel = new ViewModelProvider(this, new SettingsViewModelFactory(app.getAppContainer().settingsRepository)).get(SettingsViewModel.class);
        binding.backButton.setOnClickListener(v -> Navigation.findNavController(v).navigateUp());
        binding.providersButton.setOnClickListener(v -> Navigation.findNavController(v).navigate(R.id.action_settings_to_providers));
        binding.appVersion.setText(getString(R.string.app_version, BuildConfig.VERSION_NAME));
        binding.themeSpinner.setSelection(indexOf(getResources().getStringArray(R.array.theme_options), value(viewModel.getTheme(), "System default")));
        binding.languageSpinner.setSelection(indexOf(getResources().getStringArray(R.array.language_options), value(viewModel.getLanguage(), "English")));
        binding.sendOnEnter.setChecked(Boolean.TRUE.equals(viewModel.getSendOnEnter().getValue()));
        binding.showHistory.setChecked(Boolean.TRUE.equals(viewModel.getShowHistory().getValue()));
        binding.notifications.setChecked(Boolean.TRUE.equals(viewModel.getNotifications().getValue()));
        binding.themeSpinner.setOnItemSelectedListener(new SimpleItemListener() { @Override public void onSelected(AdapterView<?> p, View v, int position) {
            String selected = p.getItemAtPosition(position).toString();
            if (!selected.equals(viewModel.getTheme().getValue())) {
                viewModel.setTheme(selected);
                AIHubApplication.applyTheme(selected);
                requireActivity().recreate();
            }
        }});
        binding.languageSpinner.setOnItemSelectedListener(new SimpleItemListener() { @Override public void onSelected(AdapterView<?> p, View v, int position) { viewModel.setLanguage(p.getItemAtPosition(position).toString()); }});
        binding.sendOnEnter.setOnCheckedChangeListener((button, checked) -> viewModel.setSendOnEnter(checked));
        binding.showHistory.setOnCheckedChangeListener((button, checked) -> viewModel.setShowHistory(checked));
        binding.notifications.setOnCheckedChangeListener((button, checked) -> viewModel.setNotifications(checked));
    }
    @NonNull private static String value(@NonNull androidx.lifecycle.LiveData<String> data, @NonNull String fallback) { return data.getValue() == null ? fallback : data.getValue(); }
    private static int indexOf(@NonNull String[] values, @NonNull String value) { for (int i = 0; i < values.length; i++) if (values[i].equals(value)) return i; return 0; }
    private abstract static class SimpleItemListener implements AdapterView.OnItemSelectedListener { @Override public void onNothingSelected(AdapterView<?> parent) {} public abstract void onSelected(AdapterView<?> parent, View view, int position); @Override public void onItemSelected(AdapterView<?> parent, View view, int position, long id) { onSelected(parent, view, position); } }
    @Override public void onDestroyView() { super.onDestroyView(); binding = null; }
}
