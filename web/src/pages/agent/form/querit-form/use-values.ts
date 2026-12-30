/*
 *  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
 *  Modified for BrewRag on 2026-12-30; see MODIFICATIONS.md.
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

import { BrewRagNodeType } from '@/interfaces/database/agent';
import { isEmpty } from 'lodash';
import { useMemo } from 'react';
import { initialQueritValues } from '../../constant';
import { deserializeQueritFormValues } from './utils';

export function useValues(node?: BrewRagNodeType) {
  return useMemo(() => {
    const formData = node?.data?.form;
    const values = isEmpty(formData) ? initialQueritValues : formData;

    return deserializeQueritFormValues(values);
  }, [node?.data?.form]);
}
