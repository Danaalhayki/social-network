<script setup>
import { ref, computed } from 'vue';
import InputText from 'primevue/inputtext';
import Button from 'primevue/button';
import Message from 'primevue/message';
import Textarea from 'primevue/textarea';
import SelectButton from 'primevue/selectbutton';
import FileUpload from 'primevue/fileupload';
import Toast from 'primevue/toast';
import axios from 'axios';
import router from '../router';
import { useToast } from 'primevue/usetoast';

const toast = useToast();


// form fields
const email = ref('');
const firstName = ref('');
const lastName = ref('');
const dateOfBirth = ref('');
const nickname = ref('');
const password = ref('');
const confirmPassword = ref('');
const about = ref('');
const isPrivate = ref(null);
const avatarFile = ref(null);
const avatarPreview = ref('');

// Password validation state
const passwordErrors = ref([]);
const confirmPasswordError = ref('');
const showPasswordRequirements = ref(false);

// today's date for DOB max
const today = new Date().toISOString().split('T')[0];

// prevent special characters.
// handle emails.
const nameRegex = /^[a-zA-Z0-9_]+$/;
const emailRegex = /^[a-zA-Z0-9._%+-]+@(gmail|hotmail|outlook|yahoo)\.com$/;

// Password validation functions
const validatePassword = () => {
  const errors = [];
  const pwd = password.value;

  // Check minimum length
  if (pwd.length < 8) {
    errors.push('Password must be at least 8 characters long');
  }

  // Check for whitespace
  if (/\s/.test(pwd)) {
    errors.push('Password cannot contain spaces or whitespace');
  }

  passwordErrors.value = errors;
  return errors.length === 0;
};

const validateConfirmPassword = () => {
  if (!confirmPassword.value) {
    confirmPasswordError.value = '';
    return true;
  }

  if (password.value !== confirmPassword.value) {
    confirmPasswordError.value = 'Passwords do not match';
    return false;
  }

  confirmPasswordError.value = '';
  return true;
};

// Computed properties for password validation
const isPasswordValid = computed(() => {
  return password.value && passwordErrors.value.length === 0;
});

const isConfirmPasswordValid = computed(() => {
  return confirmPassword.value && !confirmPasswordError.value;
});

// validations
const isEmailValid = computed(() => emailRegex.test(email.value));
const isNicknameValid = computed(() => nickname.value.length <= 30 && nameRegex.test(nickname.value));
const isFirstNAme = computed(() => nameRegex.test(firstName.value));
const isLastNAme = computed(() => nameRegex.test(lastName.value));
const isDobValid = computed(() => {
  if (!dateOfBirth.value) return true;
  return new Date(dateOfBirth.value) <= new Date(today);
});
const isFormValid = computed(() => {
  return (
    email.value &&
    isEmailValid.value &&
    firstName.value &&
    isFirstNAme.value &&
    lastName.value &&
    isLastNAme.value &&
    dateOfBirth.value &&
    isDobValid.value &&
    nickname.value &&
    isNicknameValid.value &&
    password.value &&
    isPasswordValid.value &&
    confirmPassword.value &&
    isConfirmPasswordValid.value
  );
});

// handle avatar selection
const onFileSelect = (event) => {
  const file = event.files?.[0];
  if (file) {
    avatarFile.value = file;
    avatarPreview.value = URL.createObjectURL(file);
  }
};

// registration submit
const handleRegister = async () => {
  if (!isFormValid.value) {
    console.error('Form is invalid');
    return;
  }
  const formData = new FormData();
  formData.append('email', email.value);
  formData.append('firstName', firstName.value);
  formData.append('lastName', lastName.value);
  formData.append('dateOfBirth', dateOfBirth.value);
  formData.append('nickname', nickname.value);
  formData.append('password', password.value);
  formData.append('about', about.value);
  formData.append('isPrivate', isPrivate.value);
  if (avatarFile.value) {
    formData.append('avatar', avatarFile.value);
  }

  try {
    const response = await axios.post(
      'http://localhost:8080/api/register',
      formData,
      { headers: { 'Content-Type': 'multipart/form-data' } }
    );
    if (response.data.session_token) {
      localStorage.setItem('session_token', response.data.session_token);
      toast.add({
        severity: 'success',
        summary: 'Registration Successful',
        detail: 'Welcome! You are now logged in.',
        life: 3000,
        position: 'bottom-right'
      });
      const userId = response.data.userId;
      await router.push({ path: '/profile', query: { userId } });
    }
  } catch (error) {
    const errMsg = error.response?.data || error.message;
    console.error('Registration error:', errMsg);
    toast.add({
      severity: 'error',
      summary: 'Registration Failed',
      detail: errMsg,
      life: 3000,
      position: 'bottom-right'
    });
  }
};
</script>

<template>
  <div class="sign-up-in">
    <Toast position="bottom-right" />
    <div class="headings">
      <h2>Create an account</h2>
      <p>Enter your details to sign up</p>
    </div>
    <br />
    <form @submit.prevent="handleRegister" class="flex flex-column gap-2">
      <div class="upload-avatar">
        <FileUpload mode="basic" @select="onFileSelect" customUpload auto />
        <img
          v-if="avatarPreview"
          :src="avatarPreview"
          alt="Avatar preview"
          class="shadow-md rounded-xl w-full sm:w-64"
          style="filter: grayscale(100%)"
        />
      </div>

      <div class="flex flex-column gap-1">
        <InputText v-model="nickname" placeholder="Username" />

        <Message
          v-if="nickname && nickname.length > 30"
          severity="error"
          size="small"
          variant="simple"
        >
          Username should not exceed 30 characters.
        </Message>

        <Message
          v-else-if="nickname && !nameRegex.test(nickname)"
          severity="error"
          size="small"
          variant="simple"
        >
          You are not allowed to use special characters.
        </Message>
    </div>


      <div class="flexxed">
    <div class="field">
      <InputText v-model="firstName" placeholder="First Name" />
      <Message
        v-if="firstName && !nameRegex.test(firstName)"
        severity="error"
        size="small"
        variant="simple"
      >
        You are not allowed to use special characters.
      </Message>
    </div>

    <div class="field">
      <InputText v-model="lastName" placeholder="Last Name" />
      <Message
        v-if="lastName && !nameRegex.test(lastName)"
        severity="error"
        size="small"
        variant="simple"
      >
        You are not allowed to use special characters.
      </Message>
    </div>
  </div>


      <div class="flex flex-column gap-1">
        <InputText
          type="date"
          v-model="dateOfBirth"
          :max="today"
          placeholder="Date of Birth"
        />
        <Message v-if="dateOfBirth && !isDobValid" severity="error" size="small" variant="simple">
          Date of birth can’t be in the future.
        </Message>
      </div>

      <div class="flex flex-column gap-1">
        <InputText v-model="email" type="email" placeholder="Email" />
        <Message v-if="email && !isEmailValid" severity="error" size="small" variant="simple">
          Invalid email format.
        </Message>
      </div>

      <div class="flex flex-column gap-1 password-field">
        <InputText
          v-model="password"
          type="password"
          placeholder="Password"
          @input="validatePassword"
          @focus="showPasswordRequirements = true"
          @blur="showPasswordRequirements = false"
          :class="{ 'p-invalid': password && passwordErrors.length > 0 }"
        />

        <!-- Password Requirements -->
        <div v-if="showPasswordRequirements || (password && passwordErrors.length > 0)" class="password-requirements">
          <div class="requirement-item" :class="{ 'valid': password.length >= 8, 'invalid': password && password.length < 8 }">
            <i :class="password.length >= 8 ? 'pi pi-check' : 'pi pi-times'"></i>
            At least 8 characters long
          </div>
          <div class="requirement-item" :class="{ 'valid': password && !/\s/.test(password), 'invalid': password && /\s/.test(password) }">
            <i :class="password && !/\s/.test(password) ? 'pi pi-check' : 'pi pi-times'"></i>
            No spaces or whitespace
          </div>
        </div>

        <!-- Password Error Messages -->
        <Message
          v-for="error in passwordErrors"
          :key="error"
          severity="error"
          size="small"
          variant="simple"
        >
          {{ error }}
        </Message>
      </div>

      <div class="flex flex-column gap-1 password-field">
        <InputText
          v-model="confirmPassword"
          type="password"
          placeholder="Confirm Password"
          @input="validateConfirmPassword"
          :class="{ 'p-invalid': confirmPassword && confirmPasswordError }"
        />
        <Message v-if="confirmPasswordError" severity="error" size="small" variant="simple">
          {{ confirmPasswordError }}
        </Message>
        <Message v-if="confirmPassword && !confirmPasswordError && password === confirmPassword" severity="success" size="small" variant="simple">
          Passwords match!
        </Message>
      </div>
      <Textarea v-model="about" rows="5" cols="30" placeholder="About me" />

      <div class="flex flex-column gap-1 Visibility">
        <SelectButton v-model="isPrivate" :options="['Public', 'Private']" name="visibility" />
      </div>

      <Button class="black-btn" type="submit" label="Register" :disabled="!isFormValid" />

      <div class="or">
        <div class="line"></div>
        <div class="or-p"><p>or continue with</p></div>
        <div class="line"></div>
      </div>

      <Button label="Login" severity="secondary" variant="outlined" @click="$router.push('/')" />
    </form>
  </div>
</template>

<style scoped>
body {
  background-color: white !important;
}
.sign-up-in {
  margin-bottom: 5vh;
}
.upload-avatar {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  margin: 0;
}
.upload-avatar .p-fileupload-choose-button {
  width: 150px !important;
  height: 150px !important;
  border-radius: 100px !important;
}
.p-inputtext {
  width: 350px !important;
  max-width: 100% !important;
  color: grey !important;
  background-color: aliceblue !important;
  box-sizing: border-box !important;
  word-wrap: break-word !important;
  overflow-wrap: break-word !important;
}
.flexxed {
  display: flex;
  justify-content: space-between;
  gap: 10px;
}
.flexxed .p-inputtext {
  width: calc(50% - 5px) !important;
  max-width: 170px !important;
  min-width: 120px !important;
}
.p-togglebutton {
  width: 175px !important;
}
.p-button-outlined {
  background-color: white;
}

/* Password validation styles */
.password-field {
  position: relative;
}

.password-requirements {
  background-color: #f8f9fa;
  border: 1px solid #dee2e6;
  border-radius: 6px;
  padding: 12px;
  margin-top: 8px;
  font-size: 0.875rem;
}

.requirement-item {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
  transition: color 0.2s ease;
}

.requirement-item:last-child {
  margin-bottom: 0;
}

.requirement-item.valid {
  color: #28a745;
}

.requirement-item.invalid {
  color: #dc3545;
}

.requirement-item i {
  font-size: 0.75rem;
  width: 12px;
  text-align: center;
}

.p-invalid {
  border-color: #dc3545 !important;
  box-shadow: 0 0 0 0.2rem rgba(220, 53, 69, 0.25) !important;
}
</style>
